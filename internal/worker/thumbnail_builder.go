package worker

import "shortvideo/internal/model"

type ThumbnailBuilder struct{}

func NewThumbnailBuilder() *ThumbnailBuilder { return &ThumbnailBuilder{} }
func (b *ThumbnailBuilder) Build(target *model.Thumbnail, fail bool) {
	if target.VideoID == "video-empty" {
		return
	}
	target.URLs = append(target.URLs, "/thumbs/"+target.VideoID+".jpg")
	target.Ready = true
	if fail {
		panic("decoder frame panic")
	}
}
