package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"

	pb "github.com/see_u/gift-service/api/gift/v1"
	"github.com/see_u/gift-service/internal/biz"
)

type GiftService struct {
	pb.UnimplementedGiftServer

	gift   *biz.GiftUseCase
	logger *log.Helper
}

func NewGiftService(gift *biz.GiftUseCase, logger log.Logger) *GiftService {
	return &GiftService{gift: gift, logger: log.NewHelper(logger)}
}

func (s *GiftService) ListGifts(ctx context.Context, req *pb.ListGiftsRequest) (*pb.ListGiftsReply, error) {
	gifts, err := s.gift.ListGifts(ctx)
	if err != nil { return nil, err }

	items := make([]*pb.GiftInfo, len(gifts))
	for i, g := range gifts {
		items[i] = &pb.GiftInfo{
			GiftId: g.GiftId, Name: g.Name, Icon: g.Icon,
			Animation: g.Animation, Price: g.Price,
			Type: g.Type, Sort: g.Sort, Enabled: g.Enabled,
		}
	}
	return &pb.ListGiftsReply{Gifts: items}, nil
}

func (s *GiftService) GetGift(ctx context.Context, req *pb.GetGiftRequest) (*pb.GiftInfo, error) {
	g, err := s.gift.GetGift(ctx, req.GiftId)
	if err != nil { return nil, err }
	return &pb.GiftInfo{
		GiftId: g.GiftId, Name: g.Name, Icon: g.Icon,
		Animation: g.Animation, Price: g.Price,
		Type: g.Type, Sort: g.Sort, Enabled: g.Enabled,
	}, nil
}

func (s *GiftService) SendGift(ctx context.Context, req *pb.SendGiftRequest) (*pb.SendGiftReply, error) {
	success, orderID, totalPrice, balance, record, err := s.gift.SendGift(
		ctx, req.RequestId, req.UserId, req.RoomId, req.ToUserId, req.GiftId, req.Count,
	)
	if err != nil { return &pb.SendGiftReply{Success: false}, nil }

	return &pb.SendGiftReply{
		Success:    success,
		OrderId:    orderID,
		TotalPrice: totalPrice,
		Balance:    balance,
		Record: &pb.GiftRecord{
			Id: record.ID, UserId: record.UserId, RoomId: record.RoomId,
			ToUserId: record.ToUserId, GiftId: record.GiftId, GiftName: record.GiftName,
			Count: record.Count, TotalPrice: record.TotalPrice, CreatedAt: record.CreatedAt.Unix(),
		},
	}, nil
}

func (s *GiftService) GetSendHistory(ctx context.Context, req *pb.GetSendHistoryRequest) (*pb.GetSendHistoryReply, error) {
	records, total, err := s.gift.GetSendHistory(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil { return nil, err }

	items := make([]*pb.GiftRecord, len(records))
	for i, r := range records {
		items[i] = &pb.GiftRecord{
			Id: r.ID, UserId: r.UserId, RoomId: r.RoomId,
			ToUserId: r.ToUserId, GiftId: r.GiftId, GiftName: r.GiftName,
			Count: r.Count, TotalPrice: r.TotalPrice, CreatedAt: r.CreatedAt.Unix(),
		}
	}
	return &pb.GetSendHistoryReply{Records: items, Total: total}, nil
}

func (s *GiftService) GetReceiveHistory(ctx context.Context, req *pb.GetReceiveHistoryRequest) (*pb.GetReceiveHistoryReply, error) {
	records, total, err := s.gift.GetReceiveHistory(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil { return nil, err }

	items := make([]*pb.GiftRecord, len(records))
	for i, r := range records {
		items[i] = &pb.GiftRecord{
			Id: r.ID, UserId: r.UserId, RoomId: r.RoomId,
			ToUserId: r.ToUserId, GiftId: r.GiftId, GiftName: r.GiftName,
			Count: r.Count, TotalPrice: r.TotalPrice, CreatedAt: r.CreatedAt.Unix(),
		}
	}
	return &pb.GetReceiveHistoryReply{Records: items, Total: total}, nil
}

func (s *GiftService) GetTodayIncome(ctx context.Context, req *pb.GetTodayIncomeRequest) (*pb.GetTodayIncomeReply, error) {
	income, err := s.gift.GetTodayIncome(ctx, req.UserId)
	if err != nil { return nil, err }
	return &pb.GetTodayIncomeReply{Income: income}, nil
}
