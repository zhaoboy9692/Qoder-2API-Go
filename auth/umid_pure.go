// Pure-Go Alibaba SecurityGuard UMID (qoder runtime-info) protocol.
//
// Reproduces the exact macOS arm64 runtime-info 1.1.2 wire format and device
// profile (Section 0x1a/0x1b/0x1c/0x1d codecs, 44-item macOS hardware profile,
// randomized AES key index and per-section masks) and talks directly to the
// Alibaba UMID collector without requiring Qoder.app, Qoder CLI, Node or any
// embedded SGSDK binary.
package auth

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/bits"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// epUMIDRepPC 官方 macOS runtime-info 1.1.2 的阿里安全盾 UMID 上报主端点（cn-prod）。
	epUMIDRepPC = "https://pum.m.alibaba.com/repPc.json?e=1002&pn=runtime-info&os=7&sv=1.1.2&pv=NA&pt=1"
	// epUMIDRepPCFallback 海外/代理环境下主端点不可达时的备用端点（us-east-prod）。
	epUMIDRepPCFallback = "http://us-pum.alibabachengdun.com/repPc.json?e=1002&pn=runtime-info&os=7&sv=1.1.2&pv=NA&pt=1"
	// umidUserAgent 模拟 macOS NSURLSession 默认 UA（官方 NSURLRequest 未显式设置自定义 UA）。
	umidUserAgent = "runtime-info/1 CFNetwork/1568.300.101 Darwin/24.2.0"
	// umidCacheTTL UMID 缓存时长（官方令牌有效期较长，12h 足够且避免频繁请求）。
	umidCacheTTL = 12 * time.Hour

	xxhPrime1 uint64 = 11400714785074694791
	xxhPrime2 uint64 = 14029467366897019727
	xxhPrime3 uint64 = 1609587929392839161
	xxhPrime4 uint64 = 9650029242287828579
	xxhPrime5 uint64 = 2870177450012600261
)

var umidAESKeys = [10][16]byte{
	{'I', 'z', 'y', 'l', 'U', 'K', '0', 'F', '>', 'm', 'L', '8', '*', '8', 'r', '*'},
	{'u', 'j', 'q', 'h', 'o', ':', 'Z', '>', '2', '}', 'C', ')', 'i', 'R', 'F', 'U'},
	{'<', 'p', 'R', 'X', 'G', ';', '$', 'M', 's', '<', '<', 'H', 'T', 'G', '#', 'M'},
	{'.', 'G', 'B', '$', 'p', ')', 'X', 'Y', '5', '5', '_', 'M', 'u', 'O', '~', ')'},
	{'t', 'i', 'q', '+', 'J', ',', '!', 'w', ')', 'X', '@', '&', '2', 'v', '9', 'T'},
	{'L', 'E', 'd', 'K', '.', 't', 'S', 'x', ']', 's', 'a', 'Z', 'b', '!', 'j', 'i'},
	{'p', 'o', '?', '+', ',', '<', 'B', 'S', '$', '<', '=', '4', 'J', 'u', 'G', '='},
	{'t', 'Q', 'E', 'k', '}', 'L', '*', '=', '^', 'f', 'O', 'V', '9', 'Y', 'S', '3'},
	{'8', '+', 'M', '1', 'm', 'e', '~', 'u', 'L', '$', '8', 'c', 'i', 'Y', '(', '$'},
	{':', 'H', '(', 'I', '+', '$', '+', ',', '4', '@', 'A', 'q', 'Z', 'g', '0', '+'},
}

// 各 Section 块变换常量（逆向自官方 macOS arm64 runtime-info 二进制）。
var (
	umidConst1AWords = [5]uint32{0x396c669e, 0x1cb6334f, 0x8e5b19a7, 0xc72d8cd3, 0xe396c669}
	umidConst1BWords = [4]uint32{0x12997b2f, 0x894cbd97, 0xc4a65ecb, 0xe2532f65}
	umidConstCA420   = [4]uint32{0x2d4b751d, 0x96a5ba8e, 0x4b52dd47, 0xa5a96ea3}
	umidConstCA430   = [4]uint32{0x96a5ba8e, 0x4b52dd47, 0xa5a96ea3, 0xd2d4b751}
)

// 真实 Apple Silicon Mac 硬件配置池，用于按账号 UID 确定性生成高仿真 macOS 画像。
type macHardwareSpec struct {
	model      string
	hostPrefix string
	screen     string
	diskBytes  uint64
	memBytes   uint64
}

var macHardwarePool = []macHardwareSpec{
	{model: "Mac16,6", hostPrefix: "MacBook-Pro", screen: "1512*982", diskBytes: 994662584320, memBytes: 38654705664},
	{model: "Mac16,7", hostPrefix: "MacBook-Pro", screen: "1728*1117", diskBytes: 994662584320, memBytes: 51539607552},
	{model: "Mac16,8", hostPrefix: "MacBook-Pro", screen: "1512*982", diskBytes: 994662584320, memBytes: 25769803776},
	{model: "Mac16,1", hostPrefix: "MacBook-Pro", screen: "1512*982", diskBytes: 500068036608, memBytes: 17179869184},
	{model: "Mac15,6", hostPrefix: "MacBook-Pro", screen: "1512*982", diskBytes: 994662584320, memBytes: 19327352832},
	{model: "Mac15,7", hostPrefix: "MacBook-Pro", screen: "1728*1117", diskBytes: 994662584320, memBytes: 38654705664},
	{model: "Mac15,12", hostPrefix: "MacBook-Air", screen: "1470*956", diskBytes: 500068036608, memBytes: 17179869184},
	{model: "Mac15,13", hostPrefix: "MacBook-Air", screen: "1710*1112", diskBytes: 500068036608, memBytes: 25769803776},
	{model: "Mac14,5", hostPrefix: "MacBook-Pro", screen: "1512*982", diskBytes: 994662584320, memBytes: 34359738368},
	{model: "Mac14,9", hostPrefix: "MacBook-Pro", screen: "1512*982", diskBytes: 500068036608, memBytes: 17179869184},
	{model: "Mac14,10", hostPrefix: "MacBook-Pro", screen: "1728*1117", diskBytes: 994662584320, memBytes: 34359738368},
	{model: "Mac16,10", hostPrefix: "Mac-mini", screen: "2560*1440", diskBytes: 500068036608, memBytes: 25769803776},
}

var macOSVersionPool = []string{
	"Version 15.4.1 (Build 24E263)",
	"Version 15.5 (Build 24F74)",
	"Version 15.3.2 (Build 24D81)",
	"Version 15.3.1 (Build 24D70)",
	"Version 15.2 (Build 24C101)",
	"Version 14.7.4 (Build 23H420)",
}

var appleMACOUIs = [][3]byte{
	{0xf0, 0x18, 0x98},
	{0xac, 0xde, 0x48},
	{0xa4, 0x83, 0xe7},
	{0x3c, 0x22, 0xfb},
	{0xfc, 0xb2, 0x14},
	{0x88, 0x66, 0x5a},
	{0xbc, 0xd0, 0x74},
	{0x14, 0x98, 0x77},
}

// Apple 2021+ 10 位随机序列号字符集（不含易混淆字符 I/O/S/U/Z）。
const appleSerialAlphabet = "0123456789ABCDEFGHJKLMNPQRTVWXY"

var umidHTTPClient = &http.Client{Timeout: 12 * time.Second}

type umidCacheEntry struct {
	identity    RiskIdentity
	fetchedAt   time.Time
	lastReportM int64
}

var umidCache sync.Map

// ReadRiskIdentityForUID produces the genuine UMID machine ticket for one
// account UID using the pure macOS protocol. A QODER_RUNTIME_INFO executable
// can still override it, but is not required.
func ReadRiskIdentityForUID(ctx context.Context, uid string) *RiskIdentity {
	if exe := runtimeInfoOverride(); exe != "" {
		if id := readRiskIdentityExec(ctx, exe); id != nil {
			return id
		}
	}
	key := strings.TrimSpace(uid)
	if key == "" {
		key = "default-qoder-account"
	}
	var prevToken string
	var lastReportMS int64
	if v, ok := umidCache.Load(key); ok {
		if e, ok := v.(umidCacheEntry); ok {
			if time.Since(e.fetchedAt) < umidCacheTTL && e.identity.MachineToken != "" {
				cp := e.identity
				return &cp
			}
			prevToken = e.identity.MachineToken
			lastReportMS = e.lastReportM
		}
	}
	now := time.Now()
	id, err := issueUMID(ctx, key, prevToken, lastReportMS, now)
	if err != nil {
		return nil
	}
	umidCache.Store(key, umidCacheEntry{
		identity:    *id,
		fetchedAt:   now,
		lastReportM: now.UnixMilli(),
	})
	return id
}

// ReadRiskIdentity keeps the old no-account signature; check-in uses the UID
// variant so each account gets its own stable virtual device.
func ReadRiskIdentity(ctx context.Context) *RiskIdentity {
	return ReadRiskIdentityForUID(ctx, "")
}

func issueUMID(ctx context.Context, uid, prevToken string, lastReportMS int64, now time.Time) (*RiskIdentity, error) {
	pkt, err := buildUMIDRequestBody(uid+"#0", prevToken, lastReportMS, now)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, endpoint := range []string{epUMIDRepPC, epUMIDRepPCFallback} {
		id, err := postUMIDEndpoint(ctx, endpoint, pkt.BodyB64)
		if err == nil {
			return id, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func postUMIDEndpoint(ctx context.Context, endpoint, bodyB64 string) (*RiskIdentity, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(bodyB64))
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", umidUserAgent)
	req.Header.Set("Content-Type", "text/plain")
	resp, err := umidHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("umid http %d", resp.StatusCode)
	}
	var payload struct {
		DT string `json:"dt"`
		EC int    `json:"ec"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("umid json: %w", err)
	}
	if payload.EC != 200 || payload.DT == "" {
		return nil, fmt.Errorf("umid ec=%d", payload.EC)
	}
	token, err := decryptUMIDResponseDT(payload.DT)
	if err != nil {
		return nil, err
	}
	codes := deriveUMIDCodes(token, 91, 0)
	return &RiskIdentity{MachineToken: token, MachineType: codes.MachineType, MachineCode: codes.MachineCode}, nil
}

type umidRequestPacket struct {
	BodyB64  string
	HostName string
	KeyIdx   int
}

type umidSectionSpec struct {
	Tag    byte
	Blocks []byte
	Mask   []byte
}

type umidDerivedCodes struct {
	MachineType string
	MachineCode string
}

type macDeviceProfile struct {
	MAC           string
	HostName      string
	SerialNumber  string
	HardwareUUID  string
	Model         string
	OSVersion     string
	Screen        string
	DiskBytes     uint64
	MemBytes      uint64
	InstallTimeMS int64
	FirstBootMS   int64
}

// deriveMacDeviceProfile 根据账号种子确定性派生一台逼真的 Apple Silicon Mac 硬件画像。
func deriveMacDeviceProfile(sum [32]byte, now time.Time) macDeviceProfile {
	// 二次哈希提供更多独立熵字节
	sum2 := sha256.Sum256(sum[:])

	spec := macHardwarePool[int(sum[0])%len(macHardwarePool)]
	osVer := macOSVersionPool[int(sum[1])%len(macOSVersionPool)]
	oui := appleMACOUIs[int(sum[2])%len(appleMACOUIs)]

	mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
		oui[0], oui[1], oui[2], sum[3], sum[4], sum[5])

	hostSuffix := strings.ToLower(hex.EncodeToString(sum[6:8]))
	hostName := fmt.Sprintf("%s-%s.local", spec.hostPrefix, hostSuffix)

	var serialBuf [10]byte
	for i := 0; i < 10; i++ {
		serialBuf[i] = appleSerialAlphabet[int(sum2[i])%len(appleSerialAlphabet)]
	}
	// 首位尽量为字母，贴近常见 Apple 序列号观感
	if serialBuf[0] >= '0' && serialBuf[0] <= '9' {
		serialBuf[0] = appleSerialAlphabet[10+(int(sum2[10])%(len(appleSerialAlphabet)-10))]
	}

	// 标准大写 RFC 4122 UUIDv5 作为 Hardware UUID
	hwUUID := strings.ToUpper(uuidV5("apple-hw-uuid:" + hex.EncodeToString(sum[:])))

	// 持久化时间戳：首次安装（now 前 15~90 天）与首次记录（now 前 1~14 天）
	installDaysAgo := 15 + int(binary.BigEndian.Uint16(sum[8:10])%76)
	installJitterMS := int64(binary.BigEndian.Uint32(sum[10:14]) % 86400000)
	installMS := now.UnixMilli() - int64(installDaysAgo)*86400000 - installJitterMS

	firstBootDaysAgo := 1 + int(sum[14]%14)
	firstBootJitterMS := int64(binary.BigEndian.Uint32(sum[15:19]) % 86400000)
	firstBootMS := now.UnixMilli() - int64(firstBootDaysAgo)*86400000 - firstBootJitterMS
	if firstBootMS <= installMS {
		firstBootMS = installMS + 3600000
	}

	return macDeviceProfile{
		MAC:           mac,
		HostName:      hostName,
		SerialNumber:  string(serialBuf[:]),
		HardwareUUID:  hwUUID,
		Model:         spec.model,
		OSVersion:     osVer,
		Screen:        spec.screen,
		DiskBytes:     spec.diskBytes,
		MemBytes:      spec.memBytes,
		InstallTimeMS: installMS,
		FirstBootMS:   firstBootMS,
	}
}

// encodeUMIDItems 按 UMID 通用格式（uint16_be len + data）序列化字符串列表并做 PKCS#7 填充。
func encodeUMIDItems(items []string, blockSize int) []byte {
	var buf bytes.Buffer
	for _, it := range items {
		var lenBuf [2]byte
		binary.BigEndian.PutUint16(lenBuf[:], uint16(len(it)))
		buf.Write(lenBuf[:])
		buf.WriteString(it)
	}
	return umidPKCS7Pad(buf.Bytes(), blockSize)
}

// buildUMIDSection1A 构建 Section 0 (0x1a)：已有/会话令牌段（20 字节块编码）。
// 首次上报传 [""]（20B）；续期带回已有 machineToken + 32 字符随机会话串（140B / 7 块）。
func buildUMIDSection1A(prevToken string) []byte {
	var items []string
	if prevToken != "" {
		var rnd [24]byte
		_, _ = rand.Read(rnd[:])
		nonce32 := base64.RawURLEncoding.EncodeToString(rnd[:])
		items = []string{prevToken, nonce32}
	} else {
		items = []string{""}
	}
	padded := encodeUMIDItems(items, 20)
	out := make([]byte, len(padded))
	for off := 0; off < len(padded); off += 20 {
		encUMIDBlock1A(out[off:off+20], padded[off:off+20])
	}
	return out
}

// buildUMIDSection1B 构建 Section 1 (0x1b)：与官方 macOS runtime-info 1.1.2 逐项对齐的 44 项硬件画像。
func buildUMIDSection1B(sum [32]byte, lastReportMS int64, now time.Time) ([]byte, string) {
	prof := deriveMacDeviceProfile(sum, now)
	tsMS := strconv.FormatInt(now.UnixMilli(), 10)
	prevMS := "0"
	if lastReportMS > 0 {
		prevMS = strconv.FormatInt(lastReportMS, 10)
	}
	items := []string{
		"1002",                                 // 00: 业务编码 e
		tsMS,                                   // 01: 当前请求时间戳 (ms)
		prevMS,                                 // 02: 上次上报时间戳 (ms)
		"1",                                    // 03: 固定标记
		"4",                                    // 04: 固定标记
		"1.1.2",                                // 05: SDK 版本 sv
		"MacOS",                                // 06: 操作系统
		prof.OSVersion,                         // 07: macOS 版本与 Build
		"runtime-info",                         // 08: 进程名 pn
		"",                                     // 09
		"",                                     // 10
		prof.MAC,                               // 11: 主网卡 MAC（带冒号小写）
		"",                                     // 12
		"",                                     // 13
		"",                                     // 14
		"",                                     // 15
		"",                                     // 16
		"",                                     // 17
		"",                                     // 18
		prof.HostName,                          // 19: 主机名 (*.local)
		prof.SerialNumber,                      // 20: 10 位 Apple 硬件序列号
		"",                                     // 21
		"",                                     // 22
		prof.HardwareUUID,                      // 23: 大写硬件 UUID
		prof.Model,                             // 24: Mac 机型标识
		"Apple",                                // 25: 厂商
		prof.Screen,                            // 26: 屏幕分辨率 (W*H)
		strconv.FormatUint(prof.DiskBytes, 10), // 27: 磁盘总字节数
		strconv.FormatUint(prof.MemBytes, 10),  // 28: 内存总字节数
		"",                                     // 29
		"",                                     // 30
		"",                                     // 31
		"",                                     // 32
		"",                                     // 33
		strconv.FormatInt(prof.InstallTimeMS, 10), // 34: 首次安装/注册时间戳 (ms)
		"",                                      // 35
		"",                                      // 36
		"arm64",                                 // 37: CPU 架构
		"",                                      // 38
		"",                                      // 39
		"",                                      // 40
		strconv.FormatInt(prof.FirstBootMS, 10), // 41: 首次记录时间戳 (ms)
		"",                                      // 42
		"",                                      // 43
	}
	padded1B := encodeUMIDItems(items, 16)
	trans1B := make([]byte, len(padded1B))
	for off := 0; off < len(padded1B); off += 16 {
		encUMIDBlock1B(trans1B[off:off+16], padded1B[off:off+16])
	}
	return trans1B, prof.HostName
}

// buildUMIDSection1C 构建 Section 2 (0x1c)：5 个空槽位（20 字节块编码）。
func buildUMIDSection1C() []byte {
	padded := encodeUMIDItems([]string{"", "", "", "", ""}, 20)
	out := make([]byte, len(padded))
	for off := 0; off < len(padded); off += 20 {
		encUMIDBlock1C(out[off:off+20], padded[off:off+20])
	}
	return out
}

// buildUMIDSection1D 构建 Section 3 (0x1d)：macOS 扩展段 ["", "{}", ""]（16 字节块编码）。
func buildUMIDSection1D() []byte {
	padded := encodeUMIDItems([]string{"", "{}", ""}, 16)
	out := make([]byte, len(padded))
	for off := 0; off < len(padded); off += 16 {
		encUMIDBlock1D(out[off:off+16], padded[off:off+16])
	}
	return out
}

func randomBytes4(fallback []byte) []byte {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		copy(b, fallback)
	}
	return b
}

func randomKeyIdx() int {
	var b [1]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 7
	}
	return int(b[0]) % len(umidAESKeys)
}

// buildUMIDRequestBody 构造发往 repPc.json 的 Base64 加密报文。
func buildUMIDRequestBody(seedKey, prevToken string, lastReportMS int64, now time.Time) (*umidRequestPacket, error) {
	sum := sha256.Sum256([]byte("qoder-umid-" + seedKey))
	trans1A := buildUMIDSection1A(prevToken)
	trans1B, hostName := buildUMIDSection1B(sum, lastReportMS, now)
	trans1C := buildUMIDSection1C()
	trans1D := buildUMIDSection1D()

	// 与真实 macOS runtime-info 一致：每次请求随机生成 4 个段掩码与外层掩码。
	s0 := wrapUMIDSection(umidSectionSpec{Tag: 0x1a, Blocks: trans1A, Mask: randomBytes4(sum[0:4])})
	s1 := wrapUMIDSection(umidSectionSpec{Tag: 0x1b, Blocks: trans1B, Mask: randomBytes4(sum[4:8])})
	s2 := wrapUMIDSection(umidSectionSpec{Tag: 0x1c, Blocks: trans1C, Mask: randomBytes4(sum[8:12])})
	s3 := wrapUMIDSection(umidSectionSpec{Tag: 0x1d, Blocks: trans1D, Mask: randomBytes4(sum[12:16])})
	sections := bytes.Join([][]byte{s0, s1, s2, s3}, nil)

	outerXK := randomBytes4(sum[16:20])
	totalLen := uint32(12 + len(sections))
	fullPlain := make([]byte, totalLen)
	copy(fullPlain[0:4], []byte{0xcf, 0xcd, 0x00, 0x2b})
	copy(fullPlain[4:8], outerXK[:4])
	binary.BigEndian.PutUint32(fullPlain[8:12], totalLen)
	for i := 0; i < len(sections); i++ {
		fullPlain[12+i] = sections[i] ^ outerXK[i&3]
	}

	var zBuf bytes.Buffer
	zw := zlib.NewWriter(&zBuf)
	if _, err := zw.Write(fullPlain); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}

	// 与真实 macOS runtime-info 一致：每次请求随机选取 0..9 之一作为 AES Key。
	keyIdx := randomKeyIdx()
	cipherBytes, err := aes128CBCEncrypt(zBuf.Bytes(), umidAESKeys[keyIdx][:])
	if err != nil {
		return nil, err
	}
	out := make([]byte, 1+len(cipherBytes))
	out[0] = byte(keyIdx + 1)
	copy(out[1:], cipherBytes)
	return &umidRequestPacket{
		BodyB64:  base64.StdEncoding.EncodeToString(out),
		HostName: hostName,
		KeyIdx:   keyIdx,
	}, nil
}

// decryptUMIDResponseDT 解密响应 dt 字段 → eeid（即 machineToken）。
func decryptUMIDResponseDT(dtB64 string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(dtB64)
	if err != nil {
		return "", fmt.Errorf("umid dt base64: %w", err)
	}
	if len(raw) < 17 {
		return "", fmt.Errorf("umid dt too short")
	}
	idx := int(raw[0]) - 1
	if idx < 0 || idx >= len(umidAESKeys) {
		return "", fmt.Errorf("umid key index out of range: %d", idx)
	}
	plain, err := aes128CBCDecrypt(raw[1:], umidAESKeys[idx][:])
	if err != nil {
		return "", err
	}
	var inner struct {
		EEID string `json:"eeid"`
	}
	if err := json.Unmarshal(plain, &inner); err != nil {
		return "", fmt.Errorf("umid eeid parse: %w", err)
	}
	if inner.EEID == "" {
		return "", fmt.Errorf("umid empty eeid")
	}
	return inner.EEID, nil
}

// deriveUMIDCodes 由 machineToken 派生 machineType / machineCode（xxh64）。
func deriveUMIDCodes(machineToken string, vmCode, pct int) umidDerivedCodes {
	h1 := fmt.Sprintf("%016x", xxh64Sum([]byte(machineToken)))
	machineType := fmt.Sprintf("%s%02d%s", h1[:8], vmCode, h1[8:])
	p := pct
	if p >= 51 {
		p--
	}
	h2 := fmt.Sprintf("%016x", xxh64Sum([]byte(machineType)))
	machineCode := fmt.Sprintf("%s%02d%s", h2[:8], p, h2[8:])
	return umidDerivedCodes{MachineType: machineType, MachineCode: machineCode}
}

// ── 密码学原语与 4 个 Section 编解码器 ──────────────────────────────────

func extr32(wn, wm uint32, lsb uint) uint32 {
	return (wn << (32 - lsb)) | (wm >> lsb)
}

// encUMIDBlock1A 对 20 字节分块做 3 轮 extr 链 + 常量异或（Section 0x1a 编码，0x1000b363c）。
func encUMIDBlock1A(dst, src []byte) {
	w0 := binary.LittleEndian.Uint32(src[0:4])
	w1 := binary.LittleEndian.Uint32(src[4:8])
	w2 := binary.LittleEndian.Uint32(src[8:12])
	w3 := binary.LittleEndian.Uint32(src[12:16])
	w4 := binary.LittleEndian.Uint32(src[16:20])

	w8, w9, w10, w11 := w0, w1, w2, w3
	w12 := extr32(w10, w8, 0x19)
	w13 := extr32(w11, w9, 0x19)
	w10 = extr32(w4, w10, 0x19)
	w8 = extr32(w8, w11, 0x19)
	w9 = extr32(w9, w4, 0x19)

	w11 = extr32(w8, w13, 3)
	w14 := extr32(w9, w10, 3)
	w8 = extr32(w12, w8, 3)
	w9 = extr32(w13, w9, 3)
	w10 = extr32(w10, w12, 3)

	w12 = extr32(w14, w10, 0xd)
	w13 = extr32(w8, w11, 0xd)
	w14 = extr32(w9, w14, 0xd)
	w8 = extr32(w10, w8, 0xd)

	out := [5]uint32{
		w12 ^ umidConst1AWords[0],
		w13 ^ umidConst1AWords[1],
		w14 ^ umidConst1AWords[2],
		w8 ^ umidConst1AWords[3],
		extr32(w11, w9, 0xd) ^ umidConst1AWords[4],
	}
	for i := 0; i < 5; i++ {
		binary.LittleEndian.PutUint32(dst[i*4:(i+1)*4], out[i])
	}
}

// decUMIDBlock1A Section 0x1a 解码（0x1000b3738）。
func decUMIDBlock1A(dst, src []byte) {
	w0 := binary.LittleEndian.Uint32(src[0:4])
	w1 := binary.LittleEndian.Uint32(src[4:8])
	w2 := binary.LittleEndian.Uint32(src[8:12])
	w3 := binary.LittleEndian.Uint32(src[12:16])
	w4 := binary.LittleEndian.Uint32(src[16:20])

	w8 := w0 ^ umidConst1AWords[0]
	w10 := w2 ^ umidConst1AWords[2]
	w12 := extr32(w10, w8, 0x13)
	w9 := w1 ^ umidConst1AWords[1]
	w11 := w3 ^ umidConst1AWords[3]
	w13 := extr32(w11, w9, 0x13)
	w8 = extr32(w8, w11, 0x13)
	w11 = w4 ^ umidConst1AWords[4]
	w10 = extr32(w11, w10, 0x13)
	w9 = extr32(w9, w11, 0x13)

	w11 = extr32(w13, w9, 0x1d)
	w14 := extr32(w10, w12, 0x1d)
	w9 = extr32(w9, w10, 0x1d)
	w10 = extr32(w8, w13, 0x1d)
	w8 = extr32(w12, w8, 0x1d)

	w12 = extr32(w8, w10, 7)
	w13 = extr32(w11, w9, 7)
	w10 = extr32(w10, w11, 7)
	w9 = extr32(w9, w14, 7)

	out := [5]uint32{w10, w9, w12, w13, extr32(w14, w8, 7)}
	for i := 0; i < 5; i++ {
		binary.LittleEndian.PutUint32(dst[i*4:(i+1)*4], out[i])
	}
}

// encUMIDBlock1B 对 16 字节分块做字级循环移位 + 常量异或（Section 0x1b 编码，0x1000b3500）。
func encUMIDBlock1B(dst, src []byte) {
	var w [4]uint32
	for i := 0; i < 4; i++ {
		w[i] = binary.LittleEndian.Uint32(src[i*4 : (i+1)*4])
	}
	x1 := [4]uint32{w[2], w[3], w[0], w[1]}
	var comb [4]uint32
	for i := 0; i < 4; i++ {
		comb[i] = (w[i] << 17) | (x1[i] >> 15)
	}
	shuf := [4]uint32{comb[1], comb[2], comb[3], comb[0]}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(dst[i*4:(i+1)*4], shuf[i]^umidConst1BWords[i])
	}
}

// decUMIDBlock1B Section 0x1b 解码（0x1000b35a4）。
func decUMIDBlock1B(dst, src []byte) {
	var c [4]uint32
	for i := 0; i < 4; i++ {
		c[i] = binary.LittleEndian.Uint32(src[i*4:(i+1)*4]) ^ umidConst1BWords[i]
	}
	comb := [4]uint32{c[3], c[0], c[1], c[2]}
	var w [4]uint32
	for i := 0; i < 4; i++ {
		hi := comb[i] >> 17
		lo := comb[(i+2)&3] << 15
		w[i] = hi | lo
	}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(dst[i*4:(i+1)*4], w[i])
	}
}

// encUMIDBlock1C 对 20 字节分块做常量异或 + 字级移位拼接（Section 0x1c 编码，0x1000b339c）。
func encUMIDBlock1C(dst, src []byte) {
	var w [5]uint32
	for i := 0; i < 5; i++ {
		w[i] = binary.LittleEndian.Uint32(src[i*4 : (i+1)*4])
	}
	p := [5]uint32{
		w[0] ^ umidConstCA420[0],
		w[1] ^ umidConstCA430[0],
		w[2] ^ umidConstCA430[1],
		w[3] ^ umidConstCA430[2],
		w[4] ^ umidConstCA430[3],
	}
	v0 := [4]uint32{p[1], p[2], p[3], p[4]}
	v1 := [4]uint32{p[4], p[0], p[1], p[2]}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(dst[i*4:(i+1)*4], (v0[i]<<14)|(v1[i]>>18))
	}
	binary.LittleEndian.PutUint32(dst[16:20], (p[0]<<14)|(p[3]>>18))
}

// decUMIDBlock1C Section 0x1c 解码（0x1000b344c）。
func decUMIDBlock1C(dst, src []byte) {
	var w [5]uint32
	for i := 0; i < 5; i++ {
		w[i] = binary.LittleEndian.Uint32(src[i*4 : (i+1)*4])
	}
	p := [4]uint32{w[1], w[2], w[3], w[4]}
	v1 := [4]uint32{w[4], w[0], w[1], w[2]}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(dst[i*4:(i+1)*4], ((p[i]<<18)|(v1[i]>>14))^umidConstCA420[i])
	}
	binary.LittleEndian.PutUint32(dst[16:20], ((w[0]<<18)|(w[3]>>14))^umidConstCA430[3])
}

// encUMIDBlock1D 对 16 字节分块做常量异或 + 字级移位拼接（Section 0x1d 编码，0x1000b3278）。
func encUMIDBlock1D(dst, src []byte) {
	var x [4]uint32
	for i := 0; i < 4; i++ {
		x[i] = binary.LittleEndian.Uint32(src[i*4:(i+1)*4]) ^ umidConstCA420[i]
	}
	v1 := [4]uint32{x[2], x[3], x[0], x[1]}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(dst[i*4:(i+1)*4], (x[i]<<14)|(v1[i]>>18))
	}
}

// decUMIDBlock1D Section 0x1d 解码（0x1000b3308）。
func decUMIDBlock1D(dst, src []byte) {
	var c [4]uint32
	for i := 0; i < 4; i++ {
		c[i] = binary.LittleEndian.Uint32(src[i*4 : (i+1)*4])
	}
	v1 := [4]uint32{c[2], c[3], c[0], c[1]}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(dst[i*4:(i+1)*4], ((v1[i]<<18)|(c[i]>>14))^umidConstCA420[i])
	}
}

// wrapUMIDSection 把变换后分块附加 4 字节掩码，封装为 cfcd 段。
func wrapUMIDSection(spec umidSectionSpec) []byte {
	slen := uint32(len(spec.Blocks) + 11)
	out := make([]byte, slen)
	out[0] = 0xcf
	out[1] = 0xcd
	binary.BigEndian.PutUint32(out[2:6], slen)
	out[6] = spec.Tag
	copy(out[7:11], spec.Mask[:4])
	for i := 0; i < len(spec.Blocks); i++ {
		out[11+i] = spec.Blocks[i] ^ spec.Mask[(i+2)&3]
	}
	return out
}

// umidPKCS7Pad PKCS#7 填充。
func umidPKCS7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - (len(data) % blockSize)
	return append(append([]byte(nil), data...), bytes.Repeat([]byte{byte(pad)}, pad)...)
}

// aes128CBCEncrypt AES-128-CBC，key 兼作 IV。
func aes128CBCEncrypt(plain, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	padded := umidPKCS7Pad(plain, aes.BlockSize)
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, key).CryptBlocks(out, padded)
	return out, nil
}

// aes128CBCDecrypt AES-128-CBC 解密 + 严格 PKCS#7 去填充。
func aes128CBCDecrypt(ct, key []byte) ([]byte, error) {
	if len(ct) == 0 || len(ct)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("cipher length %d not aligned", len(ct))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(ct))
	cipher.NewCBCDecrypter(block, key).CryptBlocks(out, ct)
	pad := int(out[len(out)-1])
	if pad < 1 || pad > aes.BlockSize || pad > len(out) {
		return nil, fmt.Errorf("invalid pkcs7 pad %d", pad)
	}
	for i := len(out) - pad; i < len(out); i++ {
		if int(out[i]) != pad {
			return nil, fmt.Errorf("corrupted pkcs7 pad")
		}
	}
	return out[:len(out)-pad], nil
}

// xxh64Sum 标准 XXH64（seed=0）。
func xxh64Sum(data []byte) uint64 {
	n := len(data)
	idx := 0
	var h uint64
	if n >= 32 {
		var seed uint64
		v1 := seed + xxhPrime1 + xxhPrime2
		v2 := seed + xxhPrime2
		v3 := seed
		v4 := seed - xxhPrime1
		for idx <= n-32 {
			v1 = bits.RotateLeft64(v1+binary.LittleEndian.Uint64(data[idx:idx+8])*xxhPrime2, 31) * xxhPrime1
			v2 = bits.RotateLeft64(v2+binary.LittleEndian.Uint64(data[idx+8:idx+16])*xxhPrime2, 31) * xxhPrime1
			v3 = bits.RotateLeft64(v3+binary.LittleEndian.Uint64(data[idx+16:idx+24])*xxhPrime2, 31) * xxhPrime1
			v4 = bits.RotateLeft64(v4+binary.LittleEndian.Uint64(data[idx+24:idx+32])*xxhPrime2, 31) * xxhPrime1
			idx += 32
		}
		h = bits.RotateLeft64(v1, 1) + bits.RotateLeft64(v2, 7) + bits.RotateLeft64(v3, 12) + bits.RotateLeft64(v4, 18)
		for _, v := range [4]uint64{v1, v2, v3, v4} {
			k := bits.RotateLeft64(v*xxhPrime2, 31) * xxhPrime1
			h = (h^k)*xxhPrime1 + xxhPrime4
		}
	} else {
		h = xxhPrime5
	}
	h += uint64(n)
	for idx <= n-8 {
		k1 := bits.RotateLeft64(binary.LittleEndian.Uint64(data[idx:idx+8])*xxhPrime2, 31) * xxhPrime1
		h = bits.RotateLeft64(h^k1, 27)*xxhPrime1 + xxhPrime4
		idx += 8
	}
	if idx <= n-4 {
		h = bits.RotateLeft64(h^uint64(binary.LittleEndian.Uint32(data[idx:idx+4]))*xxhPrime1, 23)*xxhPrime2 + xxhPrime3
		idx += 4
	}
	for idx < n {
		h = bits.RotateLeft64(h^uint64(data[idx])*xxhPrime5, 11) * xxhPrime1
		idx++
	}
	h ^= h >> 33
	h *= xxhPrime2
	h ^= h >> 29
	h *= xxhPrime3
	h ^= h >> 32
	return h
}

// uuidV5 生成 UUIDv5（SHA-1，名字空间版），替代第三方 google/uuid。
//
// 与 google/uuid.NewSHA1(uuid.NameSpaceDNS, name) 等价：对
// `namespaceUUIDBytes || name` 做 SHA-1，取前 16 字节，置版本位(5)与变体位。
// 这里用 DNS 名字空间常量（6ba7b810-9dad-11d1-80b4-00c04fd430c8）。
func uuidV5(name string) string {
	ns := [16]byte{0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1,
		0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
	h := sha1.New()
	h.Write(ns[:])
	h.Write([]byte(name))
	sum := h.Sum(nil)
	var u [16]byte
	copy(u[:], sum[:16])
	u[6] = (u[6] & 0x0f) | 0x50 // 版本 5
	u[8] = (u[8] & 0x3f) | 0x80 // RFC 4122 变体
	return fmt.Sprintf("%x-%x-%x-%x-%x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
}
