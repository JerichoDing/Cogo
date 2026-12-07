package upload

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/field"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type picture struct {
	name string
	src  ui.ImageSource
}

func Dragger() {
	root := ui.Column().Style(s.Gap(16), s.Width(420))

	pics := ui.NewSignalFunc([]picture(nil), nil)
	root.Children(func() {
		field.Upload(field.UploadProps{
			Dragger: true, Multiple: true, MaxCount: 6, Accept: "image/*",
			Description: "PNG, JPG or GIF, up to 6 at once",
			OnFiles: func(files []field.File) {
				added := []picture{}
				for _, f := range files {
					data, err := f.ReadAll()
					if err != nil {
						continue
					}
					if img, err := ui.DecodeImage(data); err == nil {
						added = append(added, picture{f.Name, img})
					}
				}
				pics.Set(append(pics.Peek(), added...))
			},
		}, nil)
		ui.Dynamic(func() {
			list := pics.Get()
			if len(list) > 0 {
				display.ImageGroup(func(g *display.ImageGallery) {
					for _, p := range list {
						display.Image(p.src, display.ImageProps{Size: 64, Alt: p.name, Gallery: g})
					}
				}).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8))
			}
		})
	})
}
