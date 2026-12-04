package ai

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type ReelRenderRequest struct {
	ThumbnailPNG []byte
	Brand        BrandContext
}

type ReelRenderer interface {
	RenderReel(ctx context.Context, req ReelRenderRequest) (videoBytes []byte, contentType string, err error)
}

// PureGoReelRenderer encodes a valid, browser-playable multi-frame H.264 Baseline I_PCM MP4
// animated across the workspace Brand Kit colors without external binary dependencies.
type PureGoReelRenderer struct{}

func NewPureGoReelRenderer() *PureGoReelRenderer {
	return &PureGoReelRenderer{}
}

func (r *PureGoReelRenderer) RenderReel(_ context.Context, req ReelRenderRequest) ([]byte, string, error) {
	cSec := ParseHexColorOrDefault(req.Brand.SecondaryColor, color.RGBA{15, 23, 42, 255})
	cPri := ParseHexColorOrDefault(req.Brand.PrimaryColor, color.RGBA{99, 102, 241, 255})
	cAcc := ParseHexColorOrDefault(req.Brand.AccentColor, color.RGBA{245, 158, 11, 255})

	// 12 frames at 4 fps = 3.0s smooth palette pulse MP4 (48x64 portrait macroblocks: 3x4 MBs)
	const (
		mbW        = 3
		mbH        = 4
		width      = mbW * 16
		height     = mbH * 16
		frameCount = 12
		timescale  = 1000
		frameDurMs = 250
	)

	sps := buildH264SPS(mbW, mbH)
	pps := buildH264PPS()

	frames := make([][]byte, frameCount)
	for i := 0; i < frameCount; i++ {
		t := float64(i) / float64(frameCount-1)
		var frameCol color.RGBA
		if t < 0.5 {
			frameCol = blendColor(cSec, cPri, t*2)
		} else {
			frameCol = blendColor(cPri, cAcc, (t-0.5)*2)
		}
		frames[i] = buildH264IPCMFrame(mbW, mbH, frameCol, cAcc)
	}

	mp4Data := buildMP4Container(width, height, sps, pps, frames, timescale, frameDurMs)
	return mp4Data, "video/mp4", nil
}

// FFmpegReelRenderer runs an optional local ffmpeg binary when configured for live motion video export.
type FFmpegReelRenderer struct {
	binaryPath string
}

func NewFFmpegReelRenderer(binaryPath string) *FFmpegReelRenderer {
	return &FFmpegReelRenderer{binaryPath: binaryPath}
}

func (f *FFmpegReelRenderer) RenderReel(ctx context.Context, req ReelRenderRequest) ([]byte, string, error) {
	if len(req.ThumbnailPNG) == 0 {
		return nil, "", fmt.Errorf("thumbnail PNG required for ffmpeg reel render")
	}
	tmpDir, err := os.MkdirTemp("", "reel-render-*")
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	inPath := filepath.Join(tmpDir, "poster.png")
	outPath := filepath.Join(tmpDir, "reel.mp4")
	if err := os.WriteFile(inPath, req.ThumbnailPNG, 0o600); err != nil {
		return nil, "", err
	}

	renderCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		renderCtx,
		f.binaryPath,
		"-y",
		"-loop", "1",
		"-i", inPath,
		"-t", "4",
		"-vf", "scale=1080:1920,format=yuv420p",
		"-c:v", "libx264",
		"-movflags", "+faststart",
		outPath,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, "", fmt.Errorf("ffmpeg failed: %w (%s)", err, string(out))
	}

	mp4Bytes, err := os.ReadFile(outPath)
	if err != nil {
		return nil, "", err
	}
	return mp4Bytes, "video/mp4", nil
}

// --- Pure-Go H.264 Baseline I_PCM + ISO BMFF MP4 Writer ---

type bitWriter struct {
	buf      []byte
	curByte  byte
	bitsUsed uint8
}

func (bw *bitWriter) writeBit(b uint32) {
	bw.curByte = (bw.curByte << 1) | byte(b&1)
	bw.bitsUsed++
	if bw.bitsUsed == 8 {
		bw.buf = append(bw.buf, bw.curByte)
		bw.curByte = 0
		bw.bitsUsed = 0
	}
}

func (bw *bitWriter) writeBits(val uint32, n int) {
	for i := n - 1; i >= 0; i-- {
		bw.writeBit((val >> uint(i)) & 1)
	}
}

func (bw *bitWriter) writeUE(val uint32) {
	codeNum := val + 1
	bits := 0
	for tmp := codeNum; tmp > 0; tmp >>= 1 {
		bits++
	}
	for i := 0; i < bits-1; i++ {
		bw.writeBit(0)
	}
	bw.writeBits(codeNum, bits)
}

func (bw *bitWriter) alignByteZero() {
	for bw.bitsUsed != 0 {
		bw.writeBit(0)
	}
}

func (bw *bitWriter) writeTrailingBits() {
	bw.writeBit(1)
	bw.alignByteZero()
}

func (bw *bitWriter) writeRawBytesAligned(data []byte) {
	bw.alignByteZero()
	bw.buf = append(bw.buf, data...)
}

func rbspToNAL(nalHeader byte, rbsp []byte) []byte {
	out := make([]byte, 0, len(rbsp)+8)
	out = append(out, nalHeader)
	zeroCount := 0
	for _, b := range rbsp {
		if zeroCount >= 2 && b <= 0x03 {
			out = append(out, 0x03)
			zeroCount = 0
		}
		out = append(out, b)
		if b == 0 {
			zeroCount++
		} else {
			zeroCount = 0
		}
	}
	return out
}

func buildH264SPS(mbW, mbH int) []byte {
	var bw bitWriter
	bw.writeBits(66, 8)   // profile_idc = Baseline
	bw.writeBits(0xC0, 8) // constraint_set0_flag=1, constraint_set1_flag=1
	bw.writeBits(30, 8)   // level_idc = 3.0
	bw.writeUE(0)         // seq_parameter_set_id
	bw.writeUE(0)         // log2_max_frame_num_minus4
	bw.writeUE(0)         // pic_order_cnt_type
	bw.writeUE(0)         // log2_max_pic_order_cnt_lsb_minus4
	bw.writeUE(0)         // max_num_ref_frames
	bw.writeBit(0)        // gaps_in_frame_num_value_allowed_flag
	bw.writeUE(uint32(mbW - 1))
	bw.writeUE(uint32(mbH - 1))
	bw.writeBit(1) // frame_mbs_only_flag
	bw.writeBit(0) // direct_8x8_inference_flag
	bw.writeBit(0) // frame_cropping_flag
	bw.writeBit(0) // vui_parameters_present_flag
	bw.writeTrailingBits()
	return rbspToNAL(0x67, bw.buf)
}

func buildH264PPS() []byte {
	var bw bitWriter
	bw.writeUE(0)    // pic_parameter_set_id
	bw.writeUE(0)    // seq_parameter_set_id
	bw.writeBit(0)   // entropy_coding_mode_flag (CAVLC)
	bw.writeBit(0)   // bottom_field_pic_order_in_frame_present_flag
	bw.writeUE(0)    // num_slice_groups_minus1
	bw.writeUE(0)    // num_ref_idx_l0_default_active_minus1
	bw.writeUE(0)    // num_ref_idx_l1_default_active_minus1
	bw.writeBit(0)   // weighted_pred_flag
	bw.writeBits(0, 2)
	bw.writeUE(0)  // pic_init_qp_minus26
	bw.writeUE(0)  // pic_init_qs_minus26
	bw.writeUE(0)  // chroma_qp_index_offset
	bw.writeBit(0) // deblocking_filter_control_present_flag
	bw.writeBit(0) // constrained_intra_pred_flag
	bw.writeBit(0) // redundant_pic_cnt_present_flag
	bw.writeTrailingBits()
	return rbspToNAL(0x68, bw.buf)
}

func buildH264IPCMFrame(mbW, mbH int, mainCol, accentCol color.RGBA) []byte {
	var bw bitWriter
	bw.writeUE(0)      // first_mb_in_slice
	bw.writeUE(7)      // slice_type = 7 (I slice)
	bw.writeUE(0)      // pic_parameter_set_id
	bw.writeBits(0, 4) // frame_num (4 bits)
	bw.writeUE(0)      // idr_pic_id
	bw.writeBits(0, 4) // pic_order_cnt_lsb (4 bits)
	bw.writeBit(0)     // no_output_of_prior_pics_flag
	bw.writeBit(0)     // long_term_reference_flag
	bw.writeUE(0)      // slice_qp_delta

	for my := 0; my < mbH; my++ {
		for mx := 0; mx < mbW; mx++ {
			col := mainCol
			if my == 0 {
				col = accentCol
			}
			yVal, cbVal, crVal := rgbToYUV(col)
			bw.writeUE(25) // I_PCM macroblock type
			bw.alignByteZero()

			pcm := make([]byte, 384)
			for i := 0; i < 256; i++ {
				pcm[i] = yVal
			}
			for i := 256; i < 320; i++ {
				pcm[i] = cbVal
			}
			for i := 320; i < 384; i++ {
				pcm[i] = crVal
			}
			bw.writeRawBytesAligned(pcm)
		}
	}
	bw.writeTrailingBits()
	return rbspToNAL(0x65, bw.buf)
}

func rgbToYUV(c color.RGBA) (uint8, uint8, uint8) {
	r, g, b := float64(c.R), float64(c.G), float64(c.B)
	y := 16.0 + 0.257*r + 0.504*g + 0.098*b
	cb := 128.0 - 0.148*r - 0.291*g + 0.439*b
	cr := 128.0 + 0.439*r - 0.368*g - 0.071*b
	return clampByte(y), clampByte(cb), clampByte(cr)
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func mp4Box(boxType string, payload []byte) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.BigEndian, uint32(len(payload)+8))
	buf.WriteString(boxType)
	buf.Write(payload)
	return buf.Bytes()
}

func mp4FullBox(boxType string, version uint8, flags uint32, payload []byte) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.BigEndian, uint32(len(payload)+12))
	buf.WriteString(boxType)
	buf.WriteByte(version)
	buf.WriteByte(byte(flags >> 16))
	buf.WriteByte(byte(flags >> 8))
	buf.WriteByte(byte(flags))
	buf.Write(payload)
	return buf.Bytes()
}

func buildMP4Container(width, height int, sps, pps []byte, nalFrames [][]byte, timescale, frameDur uint32) []byte {
	// ftyp box
	var ftypPayload bytes.Buffer
	ftypPayload.WriteString("isom")
	_ = binary.Write(&ftypPayload, binary.BigEndian, uint32(512))
	ftypPayload.WriteString("isomiso2avc1mp41")
	ftyp := mp4Box("ftyp", ftypPayload.Bytes())

	// Build length-prefixed AVCC samples + sizes
	samples := make([][]byte, len(nalFrames))
	sampleSizes := make([]uint32, len(nalFrames))
	var mdatPayload bytes.Buffer
	for i, nal := range nalFrames {
		var s bytes.Buffer
		_ = binary.Write(&s, binary.BigEndian, uint32(len(nal)))
		s.Write(nal)
		samples[i] = s.Bytes()
		sampleSizes[i] = uint32(s.Len())
		mdatPayload.Write(samples[i])
	}
	mdat := mp4Box("mdat", mdatPayload.Bytes())

	totalDur := timescale * 0
	totalDur = uint32(len(nalFrames)) * frameDur

	// Pass 1 computes moov size cleanly so stco points to actual start of mdat payload!
	buildMoov := func(mdatDataOffset uint32) []byte {
		var mvhd bytes.Buffer
		_ = binary.Write(&mvhd, binary.BigEndian, uint32(0)) // creation_time
		_ = binary.Write(&mvhd, binary.BigEndian, uint32(0)) // modification_time
		_ = binary.Write(&mvhd, binary.BigEndian, timescale)
		_ = binary.Write(&mvhd, binary.BigEndian, totalDur)
		_ = binary.Write(&mvhd, binary.BigEndian, uint32(0x00010000)) // rate 1.0
		_ = binary.Write(&mvhd, binary.BigEndian, uint16(0x0100))     // volume 1.0
		mvhd.Write(make([]byte, 10))
		// Identity unity matrix
		for _, v := range []uint32{0x00010000, 0, 0, 0, 0x00010000, 0, 0, 0, 0x40000000} {
			_ = binary.Write(&mvhd, binary.BigEndian, v)
		}
		mvhd.Write(make([]byte, 24))
		_ = binary.Write(&mvhd, binary.BigEndian, uint32(2)) // next_track_id
		mvhdBox := mp4FullBox("mvhd", 0, 0, mvhd.Bytes())

		var tkhd bytes.Buffer
		_ = binary.Write(&tkhd, binary.BigEndian, uint32(0))
		_ = binary.Write(&tkhd, binary.BigEndian, uint32(0))
		_ = binary.Write(&tkhd, binary.BigEndian, uint32(1)) // track_id
		_ = binary.Write(&tkhd, binary.BigEndian, uint32(0))
		_ = binary.Write(&tkhd, binary.BigEndian, totalDur)
		tkhd.Write(make([]byte, 12))
		_ = binary.Write(&tkhd, binary.BigEndian, uint16(0)) // volume
		_ = binary.Write(&tkhd, binary.BigEndian, uint16(0))
		for _, v := range []uint32{0x00010000, 0, 0, 0, 0x00010000, 0, 0, 0, 0x40000000} {
			_ = binary.Write(&tkhd, binary.BigEndian, v)
		}
		_ = binary.Write(&tkhd, binary.BigEndian, uint32(width<<16))
		_ = binary.Write(&tkhd, binary.BigEndian, uint32(height<<16))
		tkhdBox := mp4FullBox("tkhd", 0, 0x000003, tkhd.Bytes())

		var mdhd bytes.Buffer
		_ = binary.Write(&mdhd, binary.BigEndian, uint32(0))
		_ = binary.Write(&mdhd, binary.BigEndian, uint32(0))
		_ = binary.Write(&mdhd, binary.BigEndian, timescale)
		_ = binary.Write(&mdhd, binary.BigEndian, totalDur)
		_ = binary.Write(&mdhd, binary.BigEndian, uint16(0x55C4))
		_ = binary.Write(&mdhd, binary.BigEndian, uint16(0))
		mdhdBox := mp4FullBox("mdhd", 0, 0, mdhd.Bytes())

		var hdlr bytes.Buffer
		_ = binary.Write(&hdlr, binary.BigEndian, uint32(0))
		hdlr.WriteString("vide")
		hdlr.Write(make([]byte, 12))
		hdlr.WriteString("VideoHandler\x00")
		hdlrBox := mp4FullBox("hdlr", 0, 0, hdlr.Bytes())

		var vmhd bytes.Buffer
		_ = binary.Write(&vmhd, binary.BigEndian, uint16(0))
		vmhd.Write(make([]byte, 6))
		vmhdBox := mp4FullBox("vmhd", 0, 1, vmhd.Bytes())

		urlBox := mp4FullBox("url ", 0, 1, nil)
		var dref bytes.Buffer
		_ = binary.Write(&dref, binary.BigEndian, uint32(1))
		dref.Write(urlBox)
		drefBox := mp4FullBox("dref", 0, 0, dref.Bytes())
		dinfBox := mp4Box("dinf", drefBox)

		// avcC box
		var avcc bytes.Buffer
		avcc.WriteByte(1)      // configurationVersion
		avcc.WriteByte(sps[1]) // AVCProfileIndication
		avcc.WriteByte(sps[2]) // profile_compatibility
		avcc.WriteByte(sps[3]) // AVCLevelIndication
		avcc.WriteByte(0xFF)   // lengthSizeMinusOne = 3 (4-byte NAL lengths)
		avcc.WriteByte(0xE1)   // 1 SPS
		_ = binary.Write(&avcc, binary.BigEndian, uint16(len(sps)))
		avcc.Write(sps)
		avcc.WriteByte(1) // 1 PPS
		_ = binary.Write(&avcc, binary.BigEndian, uint16(len(pps)))
		avcc.Write(pps)
		avccBox := mp4Box("avcC", avcc.Bytes())

		var avc1 bytes.Buffer
		avc1.Write(make([]byte, 6))
		_ = binary.Write(&avc1, binary.BigEndian, uint16(1)) // data_reference_index
		avc1.Write(make([]byte, 16))
		_ = binary.Write(&avc1, binary.BigEndian, uint16(width))
		_ = binary.Write(&avc1, binary.BigEndian, uint16(height))
		_ = binary.Write(&avc1, binary.BigEndian, uint32(0x00480000)) // 72 dpi
		_ = binary.Write(&avc1, binary.BigEndian, uint32(0x00480000))
		_ = binary.Write(&avc1, binary.BigEndian, uint32(0))
		_ = binary.Write(&avc1, binary.BigEndian, uint16(1))
		avc1.Write(make([]byte, 32))
		_ = binary.Write(&avc1, binary.BigEndian, uint16(0x0018))
		_ = binary.Write(&avc1, binary.BigEndian, int16(-1))
		avc1.Write(avccBox)
		avc1Box := mp4Box("avc1", avc1.Bytes())

		var stsd bytes.Buffer
		_ = binary.Write(&stsd, binary.BigEndian, uint32(1))
		stsd.Write(avc1Box)
		stsdBox := mp4FullBox("stsd", 0, 0, stsd.Bytes())

		var stts bytes.Buffer
		_ = binary.Write(&stts, binary.BigEndian, uint32(1))
		_ = binary.Write(&stts, binary.BigEndian, uint32(len(nalFrames)))
		_ = binary.Write(&stts, binary.BigEndian, frameDur)
		sttsBox := mp4FullBox("stts", 0, 0, stts.Bytes())

		var stsc bytes.Buffer
		_ = binary.Write(&stsc, binary.BigEndian, uint32(1))
		_ = binary.Write(&stsc, binary.BigEndian, uint32(1))
		_ = binary.Write(&stsc, binary.BigEndian, uint32(len(nalFrames)))
		_ = binary.Write(&stsc, binary.BigEndian, uint32(1))
		stscBox := mp4FullBox("stsc", 0, 0, stsc.Bytes())

		var stsz bytes.Buffer
		_ = binary.Write(&stsz, binary.BigEndian, uint32(0))
		_ = binary.Write(&stsz, binary.BigEndian, uint32(len(sampleSizes)))
		for _, sz := range sampleSizes {
			_ = binary.Write(&stsz, binary.BigEndian, sz)
		}
		stszBox := mp4FullBox("stsz", 0, 0, stsz.Bytes())

		var stss bytes.Buffer
		_ = binary.Write(&stss, binary.BigEndian, uint32(len(nalFrames)))
		for i := range nalFrames {
			_ = binary.Write(&stss, binary.BigEndian, uint32(i+1))
		}
		stssBox := mp4FullBox("stss", 0, 0, stss.Bytes())

		var stco bytes.Buffer
		_ = binary.Write(&stco, binary.BigEndian, uint32(1))
		_ = binary.Write(&stco, binary.BigEndian, mdatDataOffset)
		stcoBox := mp4FullBox("stco", 0, 0, stco.Bytes())

		var stbl bytes.Buffer
		stbl.Write(stsdBox)
		stbl.Write(sttsBox)
		stbl.Write(stscBox)
		stbl.Write(stszBox)
		stbl.Write(stssBox)
		stbl.Write(stcoBox)
		stblBox := mp4Box("stbl", stbl.Bytes())

		var minf bytes.Buffer
		minf.Write(vmhdBox)
		minf.Write(dinfBox)
		minf.Write(stblBox)
		minfBox := mp4Box("minf", minf.Bytes())

		var mdia bytes.Buffer
		mdia.Write(mdhdBox)
		mdia.Write(hdlrBox)
		mdia.Write(minfBox)
		mdiaBox := mp4Box("mdia", mdia.Bytes())

		var trak bytes.Buffer
		trak.Write(tkhdBox)
		trak.Write(mdiaBox)
		trakBox := mp4Box("trak", trak.Bytes())

		var moov bytes.Buffer
		moov.Write(mvhdBox)
		moov.Write(trakBox)
		return mp4Box("moov", moov.Bytes())
	}

	probeMoov := buildMoov(0)
	// Faststart layout: ftyp -> moov -> mdat (mdat payload starts at len(ftyp) + len(moov) + 8)
	mdatPayloadOffset := uint32(len(ftyp) + len(probeMoov) + 8)
	finalMoov := buildMoov(mdatPayloadOffset)

	var final bytes.Buffer
	final.Write(ftyp)
	final.Write(finalMoov)
	final.Write(mdat)
	return final.Bytes()
}
