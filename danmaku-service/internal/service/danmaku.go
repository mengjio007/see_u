package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"

	pb "github.com/see_u/danmaku-service/api/danmaku/v1"
	"github.com/see_u/danmaku-service/internal/biz"
)

type DanmakuService struct {
	pb.UnimplementedDanmakuServer

	danmaku *biz.DanmakuUseCase
	logger  *log.Helper
}

func NewDanmakuService(danmaku *biz.DanmakuUseCase, logger log.Logger) *DanmakuService {
	return &DanmakuService{
		danmaku: danmaku,
		logger:  log.NewHelper(logger),
	}
}

func (s *DanmakuService) SendDanmaku(ctx context.Context, req *pb.SendDanmakuRequest) (*pb.SendDanmakuReply, error) {
	d, err := s.danmaku.SendDanmaku(ctx, req.RoomId, req.UserId, "", "", req.Content, req.Type, req.Position, req.Color)
	if err != nil {
		return nil, err
	}
	return &pb.SendDanmakuReply{
		Message: s.toDanmakuMessage(d),
	}, nil
}

func (s *DanmakuService) GetHistory(ctx context.Context, req *pb.GetHistoryRequest) (*pb.GetHistoryReply, error) {
	danmakus, cursor, hasMore, err := s.danmaku.GetHistory(ctx, req.RoomId, req.Cursor, int(req.Limit))
	if err != nil {
		return nil, err
	}

	messages := make([]*pb.DanmakuMessage, len(danmakus))
	for i, d := range danmakus {
		messages[i] = s.toDanmakuMessage(d)
	}

	return &pb.GetHistoryReply{
		Messages:   messages,
		NextCursor: cursor,
		HasMore:    hasMore,
	}, nil
}

func (s *DanmakuService) GetStats(ctx context.Context, req *pb.GetStatsRequest) (*pb.GetStatsReply, error) {
	total, today, active, err := s.danmaku.GetStats(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}
	return &pb.GetStatsReply{
		TotalCount:  total,
		TodayCount:  today,
		ActiveUsers: active,
	}, nil
}

func (s *DanmakuService) BanUser(ctx context.Context, req *pb.BanUserRequest) (*pb.BanUserReply, error) {
	if err := s.danmaku.BanUser(ctx, req.RoomId, req.UserId, req.Duration); err != nil {
		return nil, err
	}
	return &pb.BanUserReply{}, nil
}

func (s *DanmakuService) ClearRoom(ctx context.Context, req *pb.ClearRoomRequest) (*pb.ClearRoomReply, error) {
	if err := s.danmaku.ClearRoom(ctx, req.RoomId); err != nil {
		return nil, err
	}
	return &pb.ClearRoomReply{}, nil
}

func (s *DanmakuService) toDanmakuMessage(d *biz.Danmaku) *pb.DanmakuMessage {
	return &pb.DanmakuMessage{
		Id:        d.ID,
		RoomId:    d.RoomID,
		UserId:    d.UserID,
		Nickname:  d.Nickname,
		Avatar:    d.Avatar,
		Content:   d.Content,
		Type:      d.Type,
		Color:     d.Color,
		Position:  d.Position,
		CreatedAt: d.CreatedAt.Unix(),
	}
}
