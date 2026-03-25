package service

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	pb "github.com/see_u/live-service/api/live/v1"
	"github.com/see_u/live-service/internal/biz"
)

type LiveService struct {
	pb.UnimplementedLiveServer

	live   *biz.LiveUseCase
	logger *log.Helper
}

func NewLiveService(live *biz.LiveUseCase, logger log.Logger) *LiveService {
	return &LiveService{
		live:   live,
		logger: log.NewHelper(logger),
	}
}

func (s *LiveService) GetPushURL(ctx context.Context, req *pb.GetPushURLRequest) (*pb.GetPushURLReply, error) {
	pushURL, streamKey, expireAt, err := s.live.GetPushURL(ctx, req.RoomId, req.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.GetPushURLReply{
		PushUrl:   pushURL,
		StreamKey: streamKey,
		ExpireAt:  expireAt,
	}, nil
}

func (s *LiveService) VerifyStream(ctx context.Context, req *pb.VerifyStreamRequest) (*pb.VerifyStreamReply, error) {
	valid, err := s.live.VerifyStream(ctx, req.StreamKey, req.RoomId)
	if err != nil {
		return nil, err
	}
	return &pb.VerifyStreamReply{Valid: valid}, nil
}

func (s *LiveService) StreamCallback(ctx context.Context, req *pb.StreamCallbackRequest) (*pb.StreamCallbackReply, error) {
	var err error
	switch req.Event {
	case "publish":
		err = s.live.OnStreamPublish(ctx, req.RoomId, req.StreamKey)
	case "unpublish":
		err = s.live.OnStreamUnpublish(ctx, req.RoomId)
	}
	if err != nil {
		return nil, err
	}
	return &pb.StreamCallbackReply{}, nil
}

func (s *LiveService) GetPlayURL(ctx context.Context, req *pb.GetPlayURLRequest) (*pb.GetPlayURLReply, error) {
	playURL, err := s.live.GetPlayURL(ctx, req.RoomId, req.Protocol)
	if err != nil {
		return nil, err
	}
	return &pb.GetPlayURLReply{PlayUrl: playURL}, nil
}

func (s *LiveService) GetPlayURLByRoom(ctx context.Context, req *pb.GetPlayURLByRoomRequest) (*pb.GetPlayURLByRoomReply, error) {
	flv, hls, rtmp, webrtc, err := s.live.GetPlayURLByRoom(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}
	return &pb.GetPlayURLByRoomReply{
		FlvUrl:    flv,
		HlsUrl:    hls,
		RtmpUrl:   rtmp,
		WebrtcUrl: webrtc,
	}, nil
}

func (s *LiveService) GetStreamStatus(ctx context.Context, req *pb.GetStreamStatusRequest) (*pb.GetStreamStatusReply, error) {
	stream, err := s.live.GetStreamStatus(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}
	reply := &pb.GetStreamStatusReply{
		IsActive:   stream.IsActive,
		Bitrate:    stream.Bitrate,
		Resolution: stream.Resolution,
	}
	if stream.StartTime != nil {
		reply.StartTime = stream.StartTime.Unix()
		reply.Duration = time.Since(*stream.StartTime).Milliseconds()
	}
	return reply, nil
}

func (s *LiveService) GetActiveStreams(ctx context.Context, req *pb.GetActiveStreamsRequest) (*pb.GetActiveStreamsReply, error) {
	streams, total, err := s.live.GetActiveStreams(ctx)
	if err != nil {
		return nil, err
	}
	pbStreams := make([]*pb.StreamInfo, len(streams))
	for i, stream := range streams {
		pbStreams[i] = &pb.StreamInfo{
			RoomId: stream.RoomID,
		}
		if stream.StartTime != nil {
			pbStreams[i].StartTime = stream.StartTime.Unix()
			pbStreams[i].Duration = time.Since(*stream.StartTime).Milliseconds()
		}
	}
	return &pb.GetActiveStreamsReply{
		Streams: pbStreams,
		Total:   total,
	}, nil
}
