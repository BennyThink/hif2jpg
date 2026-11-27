// hif2jpg 把目录下的 HEIC/HIF 照片转换为 JPEG。
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gen2brain/h265/heic"
	"github.com/ncruces/zenity"
)

const appTitle = "HIF 转 JPG"

func main() {
	text := "95"
	for {
		var err error
		text, err = zenity.Entry("JPG 图像质量（1-100，默认 95）：",
			zenity.Title(appTitle), zenity.EntryText(text), zenity.OKLabel("选择目录…"), zenity.CancelLabel("退出"))
		if err != nil {
			return
		}
		text = strings.TrimSpace(text)
		quality, err := strconv.Atoi(text)
		if err != nil || quality < 1 || quality > 100 {
			zenity.Error("质量必须是 1 到 100 之间的整数。", zenity.Title(appTitle))
			continue
		}
		dir, err := zenity.SelectFile(zenity.Directory(), zenity.Title("选择 HIF 照片目录（JPG 输出到其中的 jpg 子目录）"))
		if err != nil {
			continue
		}
		convertDir(dir, quality)
	}
}

func convertDir(dir string, quality int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		zenity.Error(err.Error(), zenity.Title(appTitle))
		return
	}
	var files []string
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if !e.IsDir() && (ext == ".hif" || ext == ".heic" || ext == ".heif") {
			files = append(files, e.Name())
		}
	}
	if len(files) == 0 {
		zenity.Info("该目录下没有 HIF / HEIC 文件。", zenity.Title(appTitle))
		return
	}

	outDir := filepath.Join(dir, "jpg")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		zenity.Error(err.Error(), zenity.Title(appTitle))
		return
	}

	dlg, err := zenity.Progress(zenity.Title(appTitle), zenity.MaxValue(len(files)), zenity.TimeRemaining(),
		zenity.OKLabel("确定"), zenity.CancelLabel("取消"))
	if err != nil {
		zenity.Error(err.Error(), zenity.Title(appTitle))
		return
	}
	defer dlg.Close()

	done := 0
	var failed []string
	for i, name := range files {
		select {
		case <-dlg.Done(): // 用户点了取消
			zenity.Info(fmt.Sprintf("已取消，完成 %d 个。", done), zenity.Title(appTitle))
			return
		default:
		}
		dlg.Text(fmt.Sprintf("(%d/%d) %s", i+1, len(files), name))

		dst := filepath.Join(outDir, strings.TrimSuffix(name, filepath.Ext(name))+".jpg")
		if err := convertFile(filepath.Join(dir, name), dst, quality); err != nil {
			failed = append(failed, name+": "+err.Error())
		} else {
			done++
		}
		dlg.Value(i + 1)
	}

	// 停在 100% 等用户点“确定”，否则 Windows 进度条动画还没走满窗口就关了。
	dlg.Complete()
	dlg.Text(fmt.Sprintf("完成 %d 个，失败 %d 个", done, len(failed)))
	<-dlg.Done()

	if len(failed) > 0 {
		zenity.Warning(fmt.Sprintf("失败 %d 个：\n%s", len(failed), strings.Join(failed, "\n")), zenity.Title(appTitle))
	}
}

func convertFile(src, dst string, quality int) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	img, err := heic.Decode(bytes.NewReader(data), heic.Options{AutoRotate: true})
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, toRGBA(img), &jpeg.Options{Quality: quality}); err != nil {
		return err
	}
	out := buf.Bytes()

	// 把 Exif（拍摄时间、相机、镜头、GPS 等）作为 APP1 段插入到 SOI 之后。
	if raw, err := heic.RawExif(bytes.NewReader(data)); err == nil {
		tiff := fixExif(append([]byte(nil), raw...))
		if tiff != nil && len(tiff)+8 <= 0xFFFF {
			app1 := []byte{0xFF, 0xE1, 0, 0, 'E', 'x', 'i', 'f', 0, 0}
			binary.BigEndian.PutUint16(app1[2:], uint16(len(tiff)+8))
			out = append(out[:2:2], append(app1, append(tiff, out[2:]...)...)...)
		}
	}
	return os.WriteFile(dst, out, 0o644)
}

// toRGBA 转成 jpeg 编码器有快速路径的 *image.RGBA。
func toRGBA(img image.Image) *image.RGBA {
	b := img.Bounds()
	dst := image.NewRGBA(b)
	src, ok := img.(*image.NRGBA64) // 10-bit 照片解码为 NRGBA64，手动转换比 draw.Draw 快得多
	if !ok {
		draw.Draw(dst, b, img, b.Min, draw.Src)
		return dst
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		s := src.Pix[src.PixOffset(b.Min.X, y):]
		d := dst.Pix[dst.PixOffset(b.Min.X, y):]
		for x := 0; x < b.Dx(); x++ {
			a := uint32(s[x*8+6])<<8 | uint32(s[x*8+7])
			for c := 0; c < 3; c++ {
				v := (uint32(s[x*8+c*2])<<8 | uint32(s[x*8+c*2+1])) * a / 0xFFFF
				d[x*4+c] = uint8((v*255 + 0x7FFF) / 0xFFFF)
			}
			d[x*4+3] = uint8((a*255 + 0x7FFF) / 0xFFFF)
		}
	}
	return dst
}

// fixExif 处理 TIFF 格式的 Exif：
//   - Orientation 改为 1，因为像素已经旋转过了，避免看图软件再转一次；
//   - 去掉 IFD1（缩略图），并截掉 IFD0/Exif/GPS/Interop 都没有引用的尾部数据。
//     索尼 HIF 的 Exif 约 94KB，超过 JPEG 单个 APP1 段 64KB 的上限，尾部主要是填充。
//
// 解析失败返回 nil。
func fixExif(t []byte) []byte {
	if len(t) < 8 {
		return nil
	}
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return nil
	}
	typeSize := []int{0, 1, 1, 2, 4, 8, 1, 1, 2, 4, 8, 4, 8}
	end := 8

	var walk func(off, depth int) bool
	walk = func(off, depth int) bool {
		if off < 8 || off+2 > len(t) {
			return false
		}
		n := int(bo.Uint16(t[off:]))
		next := off + 2 + n*12
		if next+4 > len(t) {
			return false
		}
		end = max(end, next+4)
		for i := 0; i < n; i++ {
			e := t[off+2+i*12:]
			tag, typ, cnt, val := bo.Uint16(e), int(bo.Uint16(e[2:])), int(bo.Uint32(e[4:])), int(bo.Uint32(e[8:]))
			switch {
			case tag == 0x0112:
				bo.PutUint16(e[8:], 1)
			case (tag == 0x8769 || tag == 0x8825 || tag == 0xA005) && depth < 2: // Exif、GPS、Interop 子 IFD
				if !walk(val, depth+1) {
					return false
				}
			}
			if typ < len(typeSize) && typeSize[typ]*cnt > 4 {
				end = max(end, val+typeSize[typ]*cnt)
			}
		}
		if depth == 0 {
			bo.PutUint32(t[next:], 0)
		}
		return true
	}

	if !walk(int(bo.Uint32(t[4:])), 0) || end > len(t) {
		return nil
	}
	return t[:end]
}
