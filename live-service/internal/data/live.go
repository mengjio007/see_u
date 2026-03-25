package data

import (
	"context"
	"time"

	"github.com/see_u/live-service/internal/biz"
)

type Stream struct {
	RoomID     int64  `gorm:"primaryKey"`
	StreamKey  string `gorm:"size:64;uniqueIndex"`
	IsActive   bool   `gorm:"index:idx_active"`
	StartTime  *time.Time
	Bitrate    int64
	Resolution string `gorm:"size:32"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (Stream) TableName() string {
	return "stream"
}

type liveRepo struct {
	data *Data
}

func (r *liveRepo) CreateStream(ctx context.Context, stream *biz.Stream) error {
	po := &Stream{
		RoomID:     stream.RoomID,
		StreamKey:  stream.StreamKey,
		IsActive:   stream.IsActive,
		StartTime:  stream.StartTime,
		Bitrate:    stream.Bitrate,
		Resolution: stream.Resolution,
	}
	return r.data.db.WithContext(ctx).Create(po).Error
}

func (r *liveRepo) GetStream(ctx context.Context, roomID int64) (*biz.Stream, error) {
	var po Stream
	if err := r.data.db.WithContext(ctx).First(&po, roomID).Error; err != nil {
		return nil, err
	}
	return r.toDomain(&po), nil
}

func (r *liveRepo) GetStreamByKey(ctx context.Context, streamKey string) (*biz.Stream, error) {
	var po Stream
	if err := r.data.db.WithContext(ctx).Where("stream_key = ?", streamKey).First(&po).Error; err != nil {
		return nil, err
	}
	return r.toDomain(&po), nil
}

func (r *liveRepo) UpdateStream(ctx context.Context, stream *biz.Stream) error {
	po := &Stream{
		RoomID:     stream.RoomID,
		IsActive:   stream.IsActive,
		Bitrate:    stream.Bitrate,
		Resolution: stream.Resolution,
	}
	return r.data.db.WithContext(ctx).Model(po).Updates(po).Error
}

func (r *liveRepo) DeleteStream(ctx context.Context, roomID int64) error {
	return r.data.db.WithContext(ctx).Delete(&Stream{}, roomID).Error
}

func (r *liveRepo) GetActiveStreams(ctx context.Context) ([]*biz.Stream, error) {
	var pos []Stream
	if err := r.data.db.WithContext(ctx).Where("is_active = ?", true).Find(&pos).Error; err != nil {
		return nil, err
	}
	streams := make([]*biz.Stream, len(pos))
	for i, po := range pos {
		streams[i] = r.toDomain(&po)
	}
	return streams, nil
}

func (r *liveRepo) toDomain(po *Stream) *biz.Stream {
	return &biz.Stream{
		RoomID:     po.RoomID,
		StreamKey:  po.StreamKey,
		IsActive:   po.IsActive,
		StartTime:  po.StartTime,
		Bitrate:    po.Bitrate,
		Resolution: po.Resolution,
	}
}
