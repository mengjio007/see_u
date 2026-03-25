package proxy

import (
	"time"

	"github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc"
)

// Proxy gRPC代理
type Proxy struct {
	userConn    *grpc.ClientConn
	roomConn    *grpc.ClientConn
	liveConn    *grpc.ClientConn
	danmakuConn *grpc.ClientConn
	giftConn    *grpc.ClientConn
	walletConn  *grpc.ClientConn
	imConn      *grpc.ClientConn
}

// NewProxy 创建代理实例
func NewProxy(
	userConn *grpc.ClientConn,
	roomConn *grpc.ClientConn,
	liveConn *grpc.ClientConn,
	danmakuConn *grpc.ClientConn,
	giftConn *grpc.ClientConn,
	walletConn *grpc.ClientConn,
	imConn *grpc.ClientConn,
) *Proxy {
	return &Proxy{
		userConn:    userConn,
		roomConn:    roomConn,
		liveConn:    liveConn,
		danmakuConn: danmakuConn,
		giftConn:    giftConn,
		walletConn:  walletConn,
		imConn:      imConn,
	}
}

// RegisterRoutes 注册路由
func (p *Proxy) RegisterRoutes(srv *http.Server) {
	r := srv.Route("/")

	// 健康检查
	r.GET("/health", func(ctx http.Context) error {
		return ctx.Result(200, map[string]string{"status": "ok"})
	})

	// User服务路由
	r.POST("/v1/auth/register", p.handleUserRegister)
	r.POST("/v1/auth/login", p.handleUserLogin)
	r.POST("/v1/auth/refresh", p.handleUserRefresh)
	r.POST("/v1/auth/logout", p.handleUserLogout)
	r.GET("/v1/users/{user_id}", p.handleGetUser)
	r.PUT("/v1/users/{user_id}", p.handleUpdateUser)

	// Room服务路由
	r.POST("/v1/rooms", p.handleCreateRoom)
	r.GET("/v1/rooms/{room_id}", p.handleGetRoom)
	r.PUT("/v1/rooms/{room_id}", p.handleUpdateRoom)
	r.DELETE("/v1/rooms/{room_id}", p.handleDeleteRoom)
	r.GET("/v1/rooms", p.handleListRooms)
	r.POST("/v1/rooms/{room_id}/start", p.handleStartLive)
	r.POST("/v1/rooms/{room_id}/stop", p.handleStopLive)
	r.POST("/v1/rooms/{room_id}/enter", p.handleEnterRoom)
	r.POST("/v1/rooms/{room_id}/leave", p.handleLeaveRoom)

	// Live服务路由
	r.GET("/v1/live/push_url", p.handleGetPushURL)
	r.GET("/v1/live/play_url", p.handleGetPlayURL)

	// Danmaku服务路由
	r.POST("/v1/danmaku/send", p.handleSendDanmaku)
	r.GET("/v1/danmaku/history/{room_id}", p.handleGetDanmakuHistory)

	// Gift服务路由
	r.GET("/v1/gifts", p.handleListGifts)
	r.POST("/v1/gifts/send", p.handleSendGift)
	r.GET("/v1/gifts/history/send", p.handleGetSendHistory)
	r.GET("/v1/gifts/history/receive", p.handleGetReceiveHistory)

	// IM服务路由
	r.POST("/v1/im/send", p.handleSendMessage)
	r.GET("/v1/im/conversations", p.handleGetConversations)
	r.GET("/v1/im/messages", p.handleGetMessages)
	r.POST("/v1/im/read", p.handleMarkAsRead)
	r.GET("/v1/im/notifications", p.handleGetNotifications)
}

// ========== User服务处理 ==========

func (p *Proxy) handleUserRegister(ctx http.Context) error {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	// TODO: 调用user-service gRPC
	return ctx.Result(200, map[string]interface{}{
		"message": "register success",
		"phone":   req.Phone,
	})
}

func (p *Proxy) handleUserLogin(ctx http.Context) error {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	// TODO: 调用user-service gRPC
	return ctx.Result(200, map[string]interface{}{
		"access_token":  "mock_token",
		"refresh_token": "mock_refresh",
		"expires_in":    7200,
	})
}

func (p *Proxy) handleUserRefresh(ctx http.Context) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	return ctx.Result(200, map[string]interface{}{
		"access_token": "new_mock_token",
		"expires_in":   7200,
	})
}

func (p *Proxy) handleUserLogout(ctx http.Context) error {
	return ctx.Result(200, map[string]string{"message": "logout success"})
}

func (p *Proxy) handleGetUser(ctx http.Context) error {
	userID := ctx.Vars().Get("user_id")
	return ctx.Result(200, map[string]interface{}{
		"user_id":  userID,
		"nickname": "用户" + userID,
		"avatar":   "https://example.com/avatar.png",
	})
}

func (p *Proxy) handleUpdateUser(ctx http.Context) error {
	userID := ctx.Vars().Get("user_id")
	var req struct {
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
		Bio      string `json:"bio"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	return ctx.Result(200, map[string]interface{}{
		"user_id":  userID,
		"nickname": req.Nickname,
		"avatar":   req.Avatar,
		"bio":      req.Bio,
	})
}

// ========== Room服务处理 ==========

func (p *Proxy) handleCreateRoom(ctx http.Context) error {
	var req struct {
		Title    string   `json:"title"`
		Cover    string   `json:"cover"`
		Category string   `json:"category"`
		Tags     []string `json:"tags"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	return ctx.Result(200, map[string]interface{}{
		"room_id":  10001,
		"owner_id": 1,
		"title":    req.Title,
		"status":   2,
	})
}

func (p *Proxy) handleGetRoom(ctx http.Context) error {
	roomID := ctx.Vars().Get("room_id")
	return ctx.Result(200, map[string]interface{}{
		"room_id":      roomID,
		"owner_id":     1,
		"title":        "测试直播间",
		"status":       1,
		"online_count": 100,
	})
}

func (p *Proxy) handleUpdateRoom(ctx http.Context) error {
	roomID := ctx.Vars().Get("room_id")
	var req struct {
		Title    string   `json:"title"`
		Cover    string   `json:"cover"`
		Category string   `json:"category"`
		Tags     []string `json:"tags"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	return ctx.Result(200, map[string]interface{}{
		"room_id": roomID,
		"title":   req.Title,
	})
}

func (p *Proxy) handleDeleteRoom(ctx http.Context) error {
	return ctx.Result(200, map[string]string{"message": "delete success"})
}

func (p *Proxy) handleListRooms(ctx http.Context) error {
	category := ctx.Request().URL.Query().Get("category")
	page := ctx.Request().URL.Query().Get("page")
	return ctx.Result(200, map[string]interface{}{
		"rooms": []map[string]interface{}{
			{"room_id": 1, "title": "直播间1", "online_count": 100},
			{"room_id": 2, "title": "直播间2", "online_count": 50},
		},
		"total":    2,
		"category": category,
		"page":     page,
	})
}

func (p *Proxy) handleStartLive(ctx http.Context) error {
	roomID := ctx.Vars().Get("room_id")
	return ctx.Result(200, map[string]interface{}{
		"room_id":    roomID,
		"push_url":   "rtmp://live.example.com/live/" + roomID + "?key=xxx",
		"stream_key": "xxx",
	})
}

func (p *Proxy) handleStopLive(ctx http.Context) error {
	return ctx.Result(200, map[string]string{"message": "stop success"})
}

func (p *Proxy) handleEnterRoom(ctx http.Context) error {
	roomID := ctx.Vars().Get("room_id")
	return ctx.Result(200, map[string]interface{}{
		"room_id":  roomID,
		"play_url": "https://live.example.com/live/" + roomID + ".flv",
	})
}

func (p *Proxy) handleLeaveRoom(ctx http.Context) error {
	return ctx.Result(200, map[string]string{"message": "leave success"})
}

// ========== Live服务处理 ==========

func (p *Proxy) handleGetPushURL(ctx http.Context) error {
	roomID := ctx.Request().URL.Query().Get("room_id")
	return ctx.Result(200, map[string]interface{}{
		"push_url":   "rtmp://live.example.com/live/" + roomID,
		"stream_key": "mock_stream_key",
		"expire_at":  time.Now().Add(24 * time.Hour).Unix(),
	})
}

func (p *Proxy) handleGetPlayURL(ctx http.Context) error {
	roomID := ctx.Request().URL.Query().Get("room_id")
	protocol := ctx.Request().URL.Query().Get("protocol")
	if protocol == "" {
		protocol = "flv"
	}
	return ctx.Result(200, map[string]interface{}{
		"play_url": "https://live.example.com/live/" + roomID + "." + protocol,
	})
}

// ========== Danmaku服务处理 ==========

func (p *Proxy) handleSendDanmaku(ctx http.Context) error {
	var req struct {
		RoomID   int64  `json:"room_id"`
		Content  string `json:"content"`
		Color    string `json:"color"`
		Position int32  `json:"position"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	return ctx.Result(200, map[string]interface{}{
		"id":         1,
		"room_id":    req.RoomID,
		"content":    req.Content,
		"created_at": time.Now().Unix(),
	})
}

func (p *Proxy) handleGetDanmakuHistory(ctx http.Context) error {
	roomID := ctx.Vars().Get("room_id")
	return ctx.Result(200, map[string]interface{}{
		"room_id": roomID,
		"messages": []map[string]interface{}{
			{"id": 1, "content": "弹幕1", "created_at": time.Now().Unix()},
			{"id": 2, "content": "弹幕2", "created_at": time.Now().Unix()},
		},
		"has_more": false,
	})
}

// ========== Gift服务处理 ==========

func (p *Proxy) handleListGifts(ctx http.Context) error {
	return ctx.Result(200, map[string]interface{}{
		"gifts": []map[string]interface{}{
			{"gift_id": 1, "name": "鲜花", "price": 100, "icon": "🌹"},
			{"gift_id": 2, "name": "火箭", "price": 10000, "icon": "🚀"},
			{"gift_id": 3, "name": "跑车", "price": 50000, "icon": "🚗"},
		},
	})
}

func (p *Proxy) handleSendGift(ctx http.Context) error {
	var req struct {
		RoomID   int64 `json:"room_id"`
		ToUserID int64 `json:"to_user_id"`
		GiftID   int64 `json:"gift_id"`
		Count    int32 `json:"count"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	return ctx.Result(200, map[string]interface{}{
		"success":     true,
		"order_id":    "G123456",
		"total_price": 100,
		"balance":     9900,
	})
}

func (p *Proxy) handleGetSendHistory(ctx http.Context) error {
	return ctx.Result(200, map[string]interface{}{
		"records": []map[string]interface{}{
			{"id": 1, "gift_name": "鲜花", "count": 1, "created_at": time.Now().Unix()},
		},
		"total": 1,
	})
}

func (p *Proxy) handleGetReceiveHistory(ctx http.Context) error {
	return ctx.Result(200, map[string]interface{}{
		"records": []map[string]interface{}{
			{"id": 1, "gift_name": "火箭", "count": 1, "created_at": time.Now().Unix()},
		},
		"total": 1,
	})
}

// ========== IM服务处理 ==========

func (p *Proxy) handleSendMessage(ctx http.Context) error {
	var req struct {
		ToUserID int64  `json:"to_user_id"`
		Content  string `json:"content"`
		Type     int32  `json:"type"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	return ctx.Result(200, map[string]interface{}{
		"id":         1,
		"content":    req.Content,
		"created_at": time.Now().Unix(),
	})
}

func (p *Proxy) handleGetConversations(ctx http.Context) error {
	return ctx.Result(200, map[string]interface{}{
		"conversations": []map[string]interface{}{
			{"conversation_id": 1, "nickname": "用户1", "last_message": "你好", "unread_count": 3},
			{"conversation_id": 2, "nickname": "用户2", "last_message": "谢谢", "unread_count": 0},
		},
		"total_unread": 3,
	})
}

func (p *Proxy) handleGetMessages(ctx http.Context) error {
	otherUserID := ctx.Request().URL.Query().Get("other_user_id")
	return ctx.Result(200, map[string]interface{}{
		"other_user_id": otherUserID,
		"messages": []map[string]interface{}{
			{"id": 1, "content": "你好", "created_at": time.Now().Unix()},
			{"id": 2, "content": "你好呀", "created_at": time.Now().Unix()},
		},
	})
}

func (p *Proxy) handleMarkAsRead(ctx http.Context) error {
	var req struct {
		ConversationID int64 `json:"conversation_id"`
	}
	if err := ctx.Bind(&req); err != nil {
		return ctx.Result(400, map[string]string{"error": err.Error()})
	}
	return ctx.Result(200, map[string]string{"message": "mark as read success"})
}

func (p *Proxy) handleGetNotifications(ctx http.Context) error {
	return ctx.Result(200, map[string]interface{}{
		"notifications": []map[string]interface{}{
			{"id": 1, "type": 1, "title": "系统通知", "content": "欢迎注册", "is_read": false},
			{"id": 2, "type": 2, "title": "开播提醒", "content": "你关注的主播开播了", "is_read": false},
		},
		"unread_count": 2,
	})
}
