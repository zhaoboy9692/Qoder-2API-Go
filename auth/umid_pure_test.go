package auth

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"io"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Real token emitted by Qoder 0.6.11's runtime-info helper; derived fields are
// from the same helper run. This guards the pure-Go XXH64/mark derivation.
func TestDeriveUMIDCodesMatchesOfficialHelper(t *testing.T) {
	const token = "P1gA3ZlcOR8HqRFxFwHhRRzTX3HV_Kh39UfXgtI0W2wGc5bFukpifQQv7AYnnFvw0T0wNUao-QerzTWnqaJbyfqU"
	got := deriveUMIDCodes(token, 91, 0)
	const wantType = "e09010b691f43921cc"
	const wantCode = "0f7a6c03000dc8f753"
	if got.MachineType != wantType || got.MachineCode != wantCode {
		t.Fatalf("deriveUMIDCodes = %+v, want type=%s code=%s", got, wantType, wantCode)
	}
}

func decodeUMIDItems(t *testing.T, padded []byte, blockSize int) []string {
	t.Helper()
	if len(padded) == 0 || len(padded)%blockSize != 0 {
		t.Fatalf("padded length %d not aligned to %d", len(padded), blockSize)
	}
	pad := int(padded[len(padded)-1])
	if pad < 1 || pad > blockSize || pad > len(padded) {
		t.Fatalf("invalid pkcs7 pad %d", pad)
	}
	for i := len(padded) - pad; i < len(padded); i++ {
		if int(padded[i]) != pad {
			t.Fatalf("corrupted pkcs7 pad at %d", i)
		}
	}
	raw := padded[:len(padded)-pad]
	var items []string
	for off := 0; off < len(raw); {
		if off+2 > len(raw) {
			t.Fatalf("truncated length prefix at %d", off)
		}
		n := int(binary.BigEndian.Uint16(raw[off : off+2]))
		off += 2
		if off+n > len(raw) {
			t.Fatalf("truncated item at %d (len=%d)", off, n)
		}
		items = append(items, string(raw[off:off+n]))
		off += n
	}
	return items
}

func TestUMIDSectionCodecsMatchOfficialBinary(t *testing.T) {
	// 0x1a 空令牌块与官方 20B 编码一致
	got1AEmpty := hex.EncodeToString(buildUMIDSection1A(""))
	const want1AEmpty = "976f6530463abf1cae105287d38524ce60cf9fea"
	if got1AEmpty != want1AEmpty {
		t.Fatalf("0x1a empty = %s, want %s", got1AEmpty, want1AEmpty)
	}

	// 0x1a 续期 7 块（140B）round-trip
	const sampleTok = "P1gA3ZlcOR8HqRFxFwHhRRzTX3HV_Kh39UfXgtI0W2wGc5bFukpifQQv7AYnnFvw0T0wNUao-QerzTWnqaJbyfqU"
	enc1A := buildUMIDSection1A(sampleTok)
	if len(enc1A) != 140 {
		t.Fatalf("0x1a renewal len = %d, want 140", len(enc1A))
	}
	dec1A := make([]byte, len(enc1A))
	for off := 0; off < len(enc1A); off += 20 {
		decUMIDBlock1A(dec1A[off:off+20], enc1A[off:off+20])
	}
	items1A := decodeUMIDItems(t, dec1A, 20)
	if len(items1A) != 2 || items1A[0] != sampleTok || len(items1A[1]) != 32 {
		t.Fatalf("0x1a renewal decoded = %q, want [sampleTok, 32-char nonce]", items1A)
	}

	// 0x1c 与官方常量逐字节一致
	enc1C := buildUMIDSection1C()
	const want1C = "37b6a36e52cb5137a9652ad956d056afe86b47dd"
	if hex.EncodeToString(enc1C) != want1C {
		t.Fatalf("0x1c = %x, want %s", enc1C, want1C)
	}
	dec1C := make([]byte, len(enc1C))
	decUMIDBlock1C(dec1C, enc1C)
	items1C := decodeUMIDItems(t, dec1C, 20)
	if len(items1C) != 5 {
		t.Fatalf("0x1c items = %q, want 5 empty strings", items1C)
	}

	// 0x1d 与官方 macOS 抓包/LLDB 实测值逐字节一致
	enc1D := buildUMIDSection1D()
	const want1D = "d65047dd686bfd71d2cb53b5a9e5aa59"
	if hex.EncodeToString(enc1D) != want1D {
		t.Fatalf("0x1d = %x, want %s", enc1D, want1D)
	}
	dec1D := make([]byte, len(enc1D))
	decUMIDBlock1D(dec1D, enc1D)
	items1D := decodeUMIDItems(t, dec1D, 16)
	if len(items1D) != 3 || items1D[0] != "" || items1D[1] != "{}" || items1D[2] != "" {
		t.Fatalf("0x1d items = %q, want [\"\", \"{}\", \"\"]", items1D)
	}
}

func TestBuildUMIDRequestBodyMacOSRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	pkt, err := buildUMIDRequestBody("uid-mac-test#0", "", 0, now)
	if err != nil {
		t.Fatalf("buildUMIDRequestBody error: %v", err)
	}

	// 完整逆向解包
	raw, err := base64.StdEncoding.DecodeString(pkt.BodyB64)
	if err != nil {
		t.Fatalf("base64 decode: %v", err)
	}
	keyIdx := int(raw[0]) - 1
	if keyIdx != pkt.KeyIdx || keyIdx < 0 || keyIdx >= len(umidAESKeys) {
		t.Fatalf("unexpected keyIdx: raw=%d pkt=%d", keyIdx, pkt.KeyIdx)
	}
	zData, err := aes128CBCDecrypt(raw[1:], umidAESKeys[keyIdx][:])
	if err != nil {
		t.Fatalf("aes decrypt: %v", err)
	}
	zr, err := zlib.NewReader(bytes.NewReader(zData))
	if err != nil {
		t.Fatalf("zlib reader: %v", err)
	}
	fullPlain, err := io.ReadAll(zr)
	_ = zr.Close()
	if err != nil {
		t.Fatalf("zlib read: %v", err)
	}
	if !bytes.Equal(fullPlain[0:4], []byte{0xcf, 0xcd, 0x00, 0x2b}) {
		t.Fatalf("bad outer magic: %x", fullPlain[0:4])
	}
	outerXK := fullPlain[4:8]
	totalLen := binary.BigEndian.Uint32(fullPlain[8:12])
	if int(totalLen) != len(fullPlain) {
		t.Fatalf("totalLen=%d != len=%d", totalLen, len(fullPlain))
	}
	sections := make([]byte, len(fullPlain)-12)
	for i := range sections {
		sections[i] = fullPlain[12+i] ^ outerXK[i&3]
	}

	parsed := map[byte][]byte{}
	for off := 0; off < len(sections); {
		if sections[off] != 0xcf || sections[off+1] != 0xcd {
			t.Fatalf("bad section magic at %d: %x", off, sections[off:off+2])
		}
		slen := int(binary.BigEndian.Uint32(sections[off+2 : off+6]))
		tag := sections[off+6]
		mask := sections[off+7 : off+11]
		encBlocks := sections[off+11 : off+slen]
		blocks := make([]byte, len(encBlocks))
		for i := range encBlocks {
			blocks[i] = encBlocks[i] ^ mask[(i+2)&3]
		}
		parsed[tag] = blocks
		off += slen
	}
	for _, tag := range []byte{0x1a, 0x1b, 0x1c, 0x1d} {
		if _, ok := parsed[tag]; !ok {
			t.Fatalf("missing section 0x%x", tag)
		}
	}

	// 解码 0x1b 验证 44 项真实 macOS 画像
	b1B := parsed[0x1b]
	dec1B := make([]byte, len(b1B))
	for off := 0; off < len(b1B); off += 16 {
		decUMIDBlock1B(dec1B[off:off+16], b1B[off:off+16])
	}
	items := decodeUMIDItems(t, dec1B, 16)
	if len(items) != 44 {
		t.Fatalf("0x1b item count = %d, want 44", len(items))
	}
	if items[0] != "1002" || items[5] != "1.1.2" || items[6] != "MacOS" || items[8] != "runtime-info" {
		t.Fatalf("unexpected header items: %q %q %q %q", items[0], items[5], items[6], items[8])
	}
	if !strings.HasPrefix(items[7], "Version ") || !strings.Contains(items[7], "(Build ") {
		t.Fatalf("unexpected macOS version: %q", items[7])
	}
	if !regexp.MustCompile(`^[0-9a-f]{2}(:[0-9a-f]{2}){5}$`).MatchString(items[11]) || strings.HasPrefix(items[11], "00:16:3e") {
		t.Fatalf("unexpected MAC: %q", items[11])
	}
	if !strings.HasSuffix(items[19], ".local") || strings.HasPrefix(items[19], "qoder-") {
		t.Fatalf("unexpected hostname: %q", items[19])
	}
	if len(items[20]) != 10 {
		t.Fatalf("unexpected serial length: %q", items[20])
	}
	if !regexp.MustCompile(`^[0-9A-F]{8}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{12}$`).MatchString(items[23]) ||
		strings.HasPrefix(items[23], "00000000-") {
		t.Fatalf("unexpected hardware UUID: %q", items[23])
	}
	if !strings.HasPrefix(items[24], "Mac") || items[25] != "Apple" || !strings.Contains(items[26], "*") {
		t.Fatalf("unexpected hardware spec: model=%q vendor=%q screen=%q", items[24], items[25], items[26])
	}
	if items[27] == "" || items[28] == "" || strings.Contains(items[28], "MemTotal") {
		t.Fatalf("unexpected disk/mem: disk=%q mem=%q", items[27], items[28])
	}
	if items[34] == "" || items[37] != "arm64" || items[41] == "" {
		t.Fatalf("unexpected tail items: [34]=%q [37]=%q [41]=%q", items[34], items[37], items[41])
	}

	// 验证 keyIdx 与外层报文随机化（多次构造不全相同）
	seenKeys := map[int]bool{}
	seenBodies := map[string]bool{}
	for i := 0; i < 20; i++ {
		p, err := buildUMIDRequestBody("uid-mac-test#0", "", 0, now)
		if err != nil {
			t.Fatalf("build #%d: %v", i, err)
		}
		seenKeys[p.KeyIdx] = true
		seenBodies[p.BodyB64] = true
	}
	if len(seenKeys) < 2 {
		t.Fatalf("expected randomized keyIdx across 20 packets, got %v", seenKeys)
	}
	if len(seenBodies) < 18 {
		t.Fatalf("expected randomized packets, got only %d unique bodies", len(seenBodies))
	}
}
