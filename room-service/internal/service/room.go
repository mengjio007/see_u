package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"

	pb "github.com/see_u/room-service/api/room/v1"
	"github.com/see_u/room-service/internal/biz"
)

type RoomService struct {
	pb.UnimplementedRoomServer

	room   *biz.RoomUseCase
	logger *log.Helper
}

func NewRoomService(room *biz.RoomUseCase, logger log.Logger) *RoomService {
	return &RoomService{
		room:   room,
		logger: log.NewHelper(logger),
	}
}

func (s *RoomService) CreateRoom(ctx context.Context, req *pb.CreateRoomRequest) (*pb.RoomInfo, error) {
	room, err := s.room.CreateRoom(ctx, req.OwnerId, req.Title, req.Cover, req.Category, req.Tags)
	if err != nil {
		return nil, err
	}
	return s.toRoomInfo(room), nil
}

func (s *RoomService) GetRoom(ctx context.Context, req *pb.GetRoomRequest) (*pb.RoomInfo, error) {
	room, err := s.room.GetRoom(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}
	return s.toRoomInfo(room), nil
}

func (s *RoomService) UpdateRoom(ctx context.Context, req *pb.UpdateRoomRequest) (*pb.RoomInfo, error) {
	room, err := s.room.UpdateRoom(ctx, req.RoomId, req.OwnerId, req.Title, req.Cover, req.Category, req.Tags)
	if err != nil {
		return nil, err
	}
	return s.toRoomInfo(room), nil
}

func (s *RoomService) DeleteRoom(ctx context.Context, req *pb.DeleteRoomRequest) (*pb.DeleteRoomReply, error) {
	if err := s.room.DeleteRoom(ctx, req.RoomId, req.OwnerId); err != nil {
		return nil, err
	}
	return &pb.DeleteRoomReply{}, nil
}

func (s *RoomService) ListRooms(ctx context.Context, req *pb.ListRoomsRequest) (*pb.ListRoomsReply, error) {
	rooms, total, err := s.room.ListRooms(ctx, req.Category, req.Status, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}

	roomInfos := make([]*pb.RoomInfo, len(rooms))
	for i, room := range rooms {
		roomInfos[i] = s.toRoomInfo(room)
	}

	return &pb.ListRoomsReply{
		Rooms: roomInfos,
		Total: total,
	}, nil
}

func (s *RoomService) StartLive(ctx context.Context, req *pb.StartLiveRequest) (*pb.StartLiveReply, error) {
	pushURL, streamKey, err := s.room.StartLive(ctx, req.RoomId, req.OwnerId)
	if err != nil {
		return nil, err
	}
	return &pb.StartLiveReply{
		PushUrl:   pushURL,
		StreamKey: streamKey,
	}, nil
}

func (s *RoomService) StopLive(ctx context.Context, req *pb.StopLiveRequest) (*pb.StopLiveReply, error) {
	if err := s.room.StopLive(ctx, req.RoomId, req.OwnerId); err != nil {
		return nil, err
	}
	return &pb.StopLiveReply{}, nil
}

func (s *RoomService) GetLiveStatus(ctx context.Context, req *pb.GetLiveStatusRequest) (*pb.GetLiveStatusReply, error) {
	status, onlineCount, duration, err := s.room.GetLiveStatus(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}
	return &pb.GetLiveStatusReply{
		Status:      status,
		OnlineCount: onlineCount,
		Duration:    duration,
	}, nil
}

func (s *RoomService) EnterRoom(ctx context.Context, req *pb.EnterRoomRequest) (*pb.EnterRoomReply, error) {
	playURL, err := s.room.EnterRoom(ctx, req.RoomId, req.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.EnterRoomReply{
		PlayUrl: playURL,
	}, nil
}

func (s *RoomService) LeaveRoom(ctx context.Context, req *pb.LeaveRoomRequest) (*pb.LeaveRoomReply, error) {
	if err := s.room.LeaveRoom(ctx, req.RoomId, req.UserId); err != nil {
		return nil, err
	}
	return &pb.LeaveRoomReply{}, nil
}

func (s *RoomService) GetOnlineCount(ctx context.Context, req *pb.GetOnlineCountRequest) (*pb.GetOnlineCountReply, error) {
	count, err := s.room.GetOnlineCount(ctx, req.RoomId)
	if err != nil {
		return nil, err
	}
	return &pb.GetOnlineCountReply{
		Count: count,
	}, nil
}

func (s *RoomService) toRoomInfo(room *biz.Room) *pb.RoomInfo {
	return &pb.RoomInfo{
		RoomId:       room.ID,
		OwnerId:      room.OwnerID,
		Title:        room.Title,
		Cover:        room.Cover,
		Category:     room.Category,
		Tags:         room.Tags,
		Status:       room.Status,
		OnlineCount:  room.OnlineCount,
		TotalViewers: room.TotalViewers,
		CreatedAt:    room.CreatedAt.Unix(),
		UpdatedAt:    room.UpdatedAt.Unix(),
	}
}
