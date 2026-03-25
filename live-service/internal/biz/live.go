package biz

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrStreamNotFound = errors.New("stream not found")
	ErrStreamNotActive = errors.New("stream not active")
)

// CDNConfig CDN配置
type CDNConfig struct {
	RTMPServer  string
	HTTPSServer string
	PlayDomain  string
	Secret      string
}

// Stream 流信息
type Stream struct {
	RoomID    int64
	StreamKey string
	IsActive  bool
	StartTime *time.Time
	Bitrate   int64
	Resolution string
}

// LiveRepo 直播流仓储接口
type LiveRepo interface {
	CreateStream(ctx context.Context, stream *Stream) error
	GetStream(ctx context.Context, roomID int64) (*Stream, error)
	GetStreamByKey(ctx context.Context, streamKey string) (*Stream, error)
	UpdateStream(ctx context.Context, stream *Stream) error
	DeleteStream(ctx context.Context, roomID int64) error
	GetActiveStreams(ctx context.Context) ([]*Stream, error)
}

// LiveUseCase 直播流业务逻辑
type LiveUseCase struct {
	repo   LiveRepo
	cdn    *CDNConfig
	logger *log.Helper
}

func NewLiveUseCase(repo LiveRepo, cdn *CDNConfig, logger log.Logger) *LiveUseCase {
	return &LiveUseCase{
		repo:   repo,
		cdn:    cdn,
		logger: log.NewHelper(logger),
	}
}

// GetPushURL 获取推流地址
func (uc *LiveUseCase) GetPushURL(ctx context.Context, roomID, userID int64) (string, string, int64, error) {
	streamKey := uc.generateStreamKey(roomID, userID)
	pushURL := fmt.Sprintf("%s/%d?key=%s", uc.cdn.RTMPServer, roomID, streamKey)
	expireAt := time.Now().Add(24 * time.Hour).Unix()

	return pushURL, streamKey, expireAt, nil
}

// VerifyStream 验证流
func (uc *LiveUseCase) VerifyStream(ctx context.Context, streamKey string, roomID int64) (bool, error) {
	stream, err := uc.repo.GetStreamByKey(ctx, streamKey)
	if err != nil {
		return false, nil
	}
	return stream.RoomID == roomID, nil
}

// OnStreamPublish 流发布回调
func (uc *LiveUseCase) OnStreamPublish(ctx context.Context, roomID int64, streamKey string) error {
	stream := &Stream{
		RoomID:    roomID,
		StreamKey: streamKey,
		IsActive:  true,
	}
	now := time.Now()
	stream.StartTime = &now

	return uc.repo.CreateStream(ctx, stream)
}

// OnStreamUnpublish 流断开回调
func (uc *LiveUseCase) OnStreamUnpublish(ctx context.Context, roomID int64) error {
	stream, err := uc.repo.GetStream(ctx, roomID)
	if err != nil {
		return ErrStreamNotFound
	}

	stream.IsActive = false
	return uc.repo.UpdateStream(ctx, stream)
}

// GetPlayURL 获取播放地址
func (uc *LiveUseCase) GetPlayURL(ctx context.Context, roomID int64, protocol string) (string, error) {
	stream, err := uc.repo.GetStream(ctx, roomID)
	if err != nil || !stream.IsActive {
		return "", ErrStreamNotActive
	}

	var path string
	switch protocol {
	case "flv":
		path = fmt.Sprintf("/live/%d.flv", roomID)
	case "hls":
		path = fmt.Sprintf("/live/%d.m3u8", roomID)
	case "rtmp":
		path = fmt.Sprintf("/live/%d", roomID)
	default:
		path = fmt.Sprintf("/live/%d.flv", roomID)
	}

	return fmt.Sprintf("%s%s", uc.cdn.HTTPSServer, path), nil
}

// GetPlayURLByRoom 获取所有协议的播放地址
func (uc *LiveUseCase) GetPlayURLByRoom(ctx context.Context, roomID int64) (flv, hls, rtmp, webrtc string, err error) {
	stream, err := uc.repo.GetStream(ctx, roomID)
	if err != nil || !stream.IsActive {
		return "", "", "", "", ErrStreamNotActive
	}

	flv = fmt.Sprintf("%s/live/%d.flv", uc.cdn.HTTPSServer, roomID)
	hls = fmt.Sprintf("%s/live/%d.m3u8", uc.cdn.HTTPSServer, roomID)
	rtmp = fmt.Sprintf("%s/live/%d", uc.cdn.RTMPServer, roomID)
	webrtc = fmt.Sprintf("webrtc://%s/live/%d", uc.cdn.PlayDomain, roomID)

	return flv, hls, rtmp, webrtc, nil
}

// GetStreamStatus 获取流状态
func (uc *LiveUseCase) GetStreamStatus(ctx context.Context, roomID int64) (*Stream, error) {
	return uc.repo.GetStream(ctx, roomID)
}

// GetActiveStreams 获取活跃流列表
func (uc *LiveUseCase) GetActiveStreams(ctx context.Context) ([]*Stream, int64, error) {
	streams, err := uc.repo.GetActiveStreams(ctx)
	if err != nil {
		return nil, 0, err
	}
	return streams, int64(len(streams)), nil
}

func (uc *LiveUseCase) generateStreamKey(roomID, userID int64) string {
	data := fmt.Sprintf("%d:%d:%s:%d", roomID, userID, uc.cdn.Secret, time.Now().Unix())
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}
