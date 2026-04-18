package service

import (
	"context"
	"encoding/json"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type OrderService struct {
	repo        *repository.OrderRepository
	riderRepo   *repository.RiderRepository
	userRepo    *repository.UserRepository
	paymentRepo *repository.PaymentRepository
	walletRepo  *repository.WalletRepository
	messageRepo *repository.MessageRepository
}

func NewOrderService(repo *repository.OrderRepository, riderRepo *repository.RiderRepository, userRepo *repository.UserRepository, paymentRepo *repository.PaymentRepository, walletRepo *repository.WalletRepository, messageRepo *repository.MessageRepository) *OrderService {
	return &OrderService{
		repo:        repo,
		riderRepo:   riderRepo,
		userRepo:    userRepo,
		paymentRepo: paymentRepo,
		walletRepo:  walletRepo,
		messageRepo: messageRepo,
	}
}

func (s *OrderService) Create(order *model.Order) error {
	if err := validateOrder(order); err != nil {
		return err
	}
	if order.AmountFen <= 0 {
		order.AmountFen = CalcOrderPrice(order.DistanceMeter, 5.0, order.IsUrgent)
	}
	order.Status = model.OrderStatusPending
	if err := s.repo.Create(order); err != nil {
		return err
	}
	if err := s.repo.SavePickupLocation(context.Background(), order.ID, order.PickupLat, order.PickupLng); err != nil {
		return err
	}
	if err := s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   "",
		ToStatus:     model.OrderStatusPending,
		OperatorID:   order.UserID,
		OperatorRole: model.RoleUser,
		Note:         "order created",
	}); err != nil {
		return err
	}
	return s.notify(order.UserID, "order", order.ID, "订单已创建", "您的订单已创建，等待支付或接单。")
}

func (s *OrderService) List(uid uint, role, status, serviceType string, urgentOnly bool, page, size int) ([]map[string]interface{}, error) {
	list, err := s.repo.ListByFilters(uid, role, status, serviceType, urgentOnly, page, size)
	if err != nil {
		return nil, err
	}
	return s.decorateOrders(list, uid, role)
}

func (s *OrderService) Get(id uint) (*model.Order, error) {
	return s.repo.FindByID(id)
}

func (s *OrderService) GetDetailForUser(id, uid uint, role string) (map[string]interface{}, error) {
	order, err := s.GetForUser(id, uid, role)
	if err != nil {
		return nil, err
	}
	decorated, err := s.decorateOrders([]model.Order{*order}, uid, role)
	if err != nil {
		return nil, err
	}
	if len(decorated) == 0 {
		return nil, model.ErrNotFound
	}
	events, err := s.repo.ListEvents(order.ID)
	if err != nil {
		return nil, err
	}
	payment, err := s.paymentRepo.FindByOrderID(order.ID)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	result := decorated[0]
	result["events"] = events
	result["order_no"] = fmt.Sprintf("ORD%08d", order.ID)
	result["detail_action_url"] = "/pages/order/detail?id=" + strconv.FormatUint(uint64(order.ID), 10)
	if err == nil {
		result["payment"] = payment
	}
	publisher, pubErr := s.userRepo.FindByID(order.UserID)
	if pubErr == nil {
		result["publisher"] = map[string]interface{}{
			"id":         publisher.ID,
			"name":       publisher.Name,
			"avatar_url": publisher.AvatarURL,
			"score":      publisher.Score,
			"phone_masked": maskPhone(publisher.Phone),
		}
	}
	if order.CourierUserID > 0 {
		if courier, courierErr := s.userRepo.FindByID(order.CourierUserID); courierErr == nil {
			result["courier"] = map[string]interface{}{
				"id":         courier.ID,
				"name":       courier.Name,
				"avatar_url": courier.AvatarURL,
				"score":      courier.Score,
				"phone_masked": maskPhone(courier.Phone),
			}
		}
	}
	result["available_actions"] = s.availableOrderActions(order, uid, role, payment)
	result["chat_entry"] = map[string]interface{}{
		"enabled":   order.CourierUserID > 0,
		"order_id":  order.ID,
		"action_url": "/pages/chat/detail?order_id=" + strconv.FormatUint(uint64(order.ID), 10),
	}
	result["attachment_count"] = len(parseJSONStringArray(order.Attachments))
	result["attachment_preview_enabled"] = len(parseJSONStringArray(order.Attachments)) > 0
	result["service_type_meta"] = map[string]interface{}{
		"code": order.ServiceType,
		"label": serviceTypeLabel(order.ServiceType),
	}
	result["support_entry"] = map[string]interface{}{
		"title": "联系平台",
		"action_url": "/pages/support/index?order_id=" + strconv.FormatUint(uint64(order.ID), 10),
	}
	result["map_preview"] = map[string]interface{}{
		"pickup": map[string]interface{}{
			"address": order.PickupAddress,
			"lat":     order.PickupLat,
			"lng":     order.PickupLng,
		},
		"dropoff": map[string]interface{}{
			"address": order.DropoffAddress,
			"lat":     order.DropoffLat,
			"lng":     order.DropoffLng,
		},
	}
	result["timeline_summary"] = timelineSummary(events)
	return result, nil
}

func (s *OrderService) GetForUser(id, uid uint, role string) (*model.Order, error) {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if err := ensureOrderAccess(order, uid, role); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *OrderService) ListEvents(orderID uint) ([]model.OrderEvent, error) {
	return s.repo.ListEvents(orderID)
}

func (s *OrderService) ListEventsForUser(orderID, uid uint, role string) ([]model.OrderEvent, error) {
	order, err := s.GetForUser(orderID, uid, role)
	if err != nil {
		return nil, err
	}
	return s.repo.ListEvents(order.ID)
}

func (s *OrderService) Cancel(id, uid uint) error {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if order.UserID != uid {
		return model.ErrForbidden
	}
	if !CanTransitOrder(order.Status, model.OrderStatusCanceled) {
		return model.ErrInvalidStatus
	}
	from := order.Status
	order.Status = model.OrderStatusCanceled
	if err := s.repo.Update(order); err != nil {
		return err
	}
	if err := s.repo.RemovePickupLocation(context.Background(), order.ID); err != nil {
		return err
	}
	if err := s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   from,
		ToStatus:     model.OrderStatusCanceled,
		OperatorID:   uid,
		OperatorRole: model.RoleUser,
		Note:         "user canceled",
	}); err != nil {
		return err
	}
	return s.notify(order.UserID, "order", order.ID, "订单已取消", "您的订单已取消。")
}

func (s *OrderService) Accept(id, courierID uint) error {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if !CanTransitOrder(order.Status, model.OrderStatusAssigned) {
		return model.ErrInvalidStatus
	}
	from := order.Status
	order.Status = model.OrderStatusAssigned
	order.CourierUserID = courierID
	if err := s.repo.Update(order); err != nil {
		return err
	}
	if err := s.repo.RemovePickupLocation(context.Background(), order.ID); err != nil {
		return err
	}
	if err := s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   from,
		ToStatus:     model.OrderStatusAssigned,
		OperatorID:   courierID,
		OperatorRole: model.RoleCourier,
		Note:         "courier accepted",
	}); err != nil {
		return err
	}
	return s.notify(order.UserID, "order", order.ID, "订单已接单", "已有跑腿员接单，请留意后续进度。")
}

func (s *OrderService) UpdateStatus(id, courierID uint, status string) error {
	status = strings.TrimSpace(status)
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if order.CourierUserID != courierID {
		return model.ErrForbidden
	}
	if !CanTransitOrder(order.Status, status) {
		return model.ErrInvalidStatus
	}
	from := order.Status
	order.Status = status
	if err := s.repo.Update(order); err != nil {
		return err
	}
	if err := s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   from,
		ToStatus:     status,
		OperatorID:   courierID,
		OperatorRole: model.RoleCourier,
		Note:         "courier updated status",
	}); err != nil {
		return err
	}
	if err := s.notify(order.UserID, "order", order.ID, "订单状态更新", "您的订单状态已更新为 "+status+"。"); err != nil {
		return err
	}
	if status == model.OrderStatusFinished {
		if err := s.walletRepo.CreateIfAbsent(&model.WalletTransaction{
			UserID:         courierID,
			Type:           model.WalletTransactionTypeIncome,
			Title:          "订单完成收入",
			AmountFen:      order.AmountFen,
			Direction:      "in",
			Status:         model.WalletTransactionStatusSuccess,
			RelatedOrderID: order.ID,
			BizKey:         orderFinishedBizKey(order.ID),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *OrderService) AutoDispatch(orderID, requesterID uint) error {
	order, err := s.repo.FindByID(orderID)
	if err != nil {
		return err
	}
	if order.UserID != requesterID {
		return model.ErrForbidden
	}
	if order.Status != model.OrderStatusPending || order.CourierUserID != 0 {
		return model.ErrInvalidStatus
	}
	riders, err := s.riderRepo.FindOnlineRiders(context.Background())
	if err != nil {
		return err
	}
	if len(riders) == 0 {
		return conflictf("no online couriers available")
	}
	from := order.Status
	order.Status = model.OrderStatusAssigned
	order.CourierUserID = riders[0]
	if err := s.repo.Update(order); err != nil {
		return err
	}
	if err := s.repo.RemovePickupLocation(context.Background(), order.ID); err != nil {
		return err
	}
	if err := s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   from,
		ToStatus:     model.OrderStatusAssigned,
		OperatorID:   requesterID,
		OperatorRole: model.RoleUser,
		Note:         "auto dispatch assigned courier",
	}); err != nil {
		return err
	}
	return s.notify(order.UserID, "order", order.ID, "自动派单成功", "系统已为您的订单分配跑腿员。")
}

// 辅助函数
var orderTransitions = map[string]map[string]bool{
	model.OrderStatusPending: {
		model.OrderStatusAssigned: true,
		model.OrderStatusCanceled: true,
	},
	model.OrderStatusAssigned: {
		model.OrderStatusPickedUp: true,
		model.OrderStatusCanceled: true,
	},
	model.OrderStatusPickedUp: {
		model.OrderStatusDelivered: true,
	},
	model.OrderStatusDelivered: {
		model.OrderStatusFinished: true,
	},
}

func CanTransitOrder(from, to string) bool {
	next, ok := orderTransitions[from]
	if !ok {
		return false
	}
	return next[to]
}

func CalcOrderPrice(distanceMeter, weightKG float64, night bool) int64 {
	base := int64(800)
	distance := int64(distanceMeter / 1000 * 200)
	weight := int64(weightKG * 100)
	nightExtra := int64(0)
	if night {
		nightExtra = 300
	}
	total := base + distance + weight + nightExtra
	if total < 800 {
		total = 800
	}
	return total
}

func validateOrder(order *model.Order) error {
	order.ServiceType = strings.TrimSpace(order.ServiceType)
	order.PickupAddress = strings.TrimSpace(order.PickupAddress)
	order.DropoffAddress = strings.TrimSpace(order.DropoffAddress)
	order.PickupCode = strings.TrimSpace(order.PickupCode)
	order.GoodsDesc = strings.TrimSpace(order.GoodsDesc)
	order.Remark = strings.TrimSpace(order.Remark)
	order.RewardOption = strings.TrimSpace(order.RewardOption)
	if order.ServiceType == "" {
		order.ServiceType = "general_errand"
	}
	switch order.ServiceType {
	case "express_pickup", "canteen_purchase", "print_copy", "general_errand":
	default:
		return badRequestf("invalid service_type")
	}
	if order.PickupAddress == "" || order.DropoffAddress == "" || order.GoodsDesc == "" {
		return badRequestf("pickup_address, dropoff_address and goods_desc are required")
	}
	if len(order.PickupAddress) > 255 || len(order.DropoffAddress) > 255 || len(order.GoodsDesc) > 255 || len(order.Remark) > 255 || len(order.PickupCode) > 64 || len(order.RewardOption) > 32 {
		return badRequestf("order fields are too long")
	}
	if order.DistanceMeter <= 0 {
		return badRequestf("distance_meter must be greater than 0")
	}
	if order.AmountFen < 0 {
		return badRequestf("amount_fen must be greater than or equal to 0")
	}
	if order.PickupLat < -90 || order.PickupLat > 90 || order.DropoffLat < -90 || order.DropoffLat > 90 || order.PickupLng < -180 || order.PickupLng > 180 || order.DropoffLng < -180 || order.DropoffLng > 180 {
		return badRequestf("invalid latitude or longitude")
	}
	return nil
}

func (s *OrderService) ListServiceTypes() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"code":  "express_pickup",
			"name":  "快递代取",
			"icon":  "express",
			"tips":  "适合快递柜、驿站取件",
			"reward_options": []map[string]interface{}{
				{"code": "economy", "label": "经济", "amount_fen": 300},
				{"code": "recommended", "label": "推荐", "amount_fen": 500},
				{"code": "boost", "label": "加速", "amount_fen": 800},
			},
		},
		{
			"code":  "canteen_purchase",
			"name":  "食堂代买",
			"icon":  "canteen",
			"tips":  "适合食堂、外卖代买代送",
			"reward_options": []map[string]interface{}{
				{"code": "economy", "label": "经济", "amount_fen": 400},
				{"code": "recommended", "label": "推荐", "amount_fen": 600},
				{"code": "boost", "label": "加速", "amount_fen": 900},
			},
		},
		{
			"code":  "print_copy",
			"name":  "打印复印",
			"icon":  "print",
			"tips":  "适合打印店取件、资料送达",
			"reward_options": []map[string]interface{}{
				{"code": "economy", "label": "经济", "amount_fen": 300},
				{"code": "recommended", "label": "推荐", "amount_fen": 500},
				{"code": "boost", "label": "加速", "amount_fen": 700},
			},
		},
		{
			"code":  "general_errand",
			"name":  "万能跑腿",
			"icon":  "errand",
			"tips":  "适合自定义跑腿需求",
			"reward_options": []map[string]interface{}{
				{"code": "economy", "label": "经济", "amount_fen": 500},
				{"code": "recommended", "label": "推荐", "amount_fen": 800},
				{"code": "boost", "label": "加速", "amount_fen": 1200},
			},
		},
	}
}

func (s *OrderService) Nearby(lat, lng, radiusMeter float64, serviceType string, urgentOnly bool, page, size int, cursor string) (map[string]interface{}, error) {
	if radiusMeter <= 0 {
		radiusMeter = 3000
	}
	limit := page * size
	if cursor != "" {
		limit = 200
	}
	if limit < size {
		limit = size
	}
	list, err := s.repo.ListNearbyDiscoverable(context.Background(), lat, lng, radiusMeter, serviceType, urgentOnly, limit)
	if err != nil {
		return nil, err
	}
	decorated, err := s.decorateOrders(list, 0, "")
	if err != nil {
		return nil, err
	}
	filtered := make([]map[string]interface{}, 0, len(decorated))
	for _, item := range decorated {
		distance := calcDistanceMeter(lat, lng, item["pickup_lat"].(float64), item["pickup_lng"].(float64))
		if lat != 0 || lng != 0 {
			if distance > radiusMeter {
				continue
			}
		}
		item["distance_meter"] = int64(distance)
		filtered = append(filtered, item)
	}
	sort.Slice(filtered, func(i, j int) bool {
		leftDistance := filtered[i]["distance_meter"].(int64)
		rightDistance := filtered[j]["distance_meter"].(int64)
		if leftDistance == rightDistance {
			return filtered[i]["id"].(uint) > filtered[j]["id"].(uint)
		}
		return leftDistance < rightDistance
	})
	if cursor != "" {
		filtered = applyNearbyCursor(filtered, cursor)
	}
	start := (page - 1) * size
	if cursor != "" {
		start = 0
	}
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + size
	if end > len(filtered) {
		end = len(filtered)
	}
	return map[string]interface{}{
		"list":        filtered[start:end],
		"page":        page,
		"size":        size,
		"has_more":    end < len(filtered),
		"next_cursor": nextCursor(filtered, end),
	}, nil
}

func (s *OrderService) decorateOrders(list []model.Order, uid uint, role string) ([]map[string]interface{}, error) {
	userIDs := make([]uint, 0, len(list))
	userSeen := make(map[uint]bool)
	orderIDs := make([]uint, 0, len(list))
	for _, order := range list {
		orderIDs = append(orderIDs, order.ID)
		if !userSeen[order.UserID] {
			userIDs = append(userIDs, order.UserID)
			userSeen[order.UserID] = true
		}
	}
	users, err := s.userRepo.FindByIDs(userIDs)
	if err != nil {
		return nil, err
	}
	userMap := make(map[uint]model.User, len(users))
	for _, user := range users {
		userMap[user.ID] = user
	}
	payments, err := s.paymentRepo.FindByOrderIDs(orderIDs)
	if err != nil {
		return nil, err
	}
	paymentMap := make(map[uint]model.Payment, len(payments))
	for _, payment := range payments {
		paymentMap[payment.OrderID] = payment
	}
	result := make([]map[string]interface{}, 0, len(list))
	for _, order := range list {
		publisher := userMap[order.UserID]
		paymentStatus := model.PaymentStatusUnpaid
		if payment, ok := paymentMap[order.ID]; ok {
			paymentStatus = payment.Status
		}
		attachments := parseJSONStringArray(order.Attachments)
		result = append(result, map[string]interface{}{
			"id":                   order.ID,
			"user_id":              order.UserID,
			"courier_user_id":      order.CourierUserID,
			"service_type":         order.ServiceType,
			"service_type_label":   serviceTypeLabel(order.ServiceType),
			"pickup_address":       order.PickupAddress,
			"pickup_address_short": shortAddress(order.PickupAddress),
			"pickup_lat":           order.PickupLat,
			"pickup_lng":           order.PickupLng,
			"dropoff_address":      order.DropoffAddress,
			"dropoff_address_short": shortAddress(order.DropoffAddress),
			"dropoff_lat":          order.DropoffLat,
			"dropoff_lng":          order.DropoffLng,
			"pickup_code":          order.PickupCode,
			"goods_desc":           order.GoodsDesc,
			"remark":               order.Remark,
			"attachments":          attachments,
			"reward_fen":           order.AmountFen,
			"reward_yuan":          fenToYuan(order.AmountFen),
			"reward_option":        order.RewardOption,
			"is_urgent":            order.IsUrgent,
			"status":               order.Status,
			"distance_meter":       order.DistanceMeter,
			"expected_finished_at": order.ExpectedFinishedAt,
			"created_at":           order.CreatedAt,
			"published_at":         order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			"created_at_text":      humanizeCreatedAt(order.CreatedAt),
			"payment_status":       paymentStatus,
			"publisher_name":       publisher.Name,
			"publisher_score":      publisher.Score,
			"can_accept":           role == model.RoleCourier && order.Status == model.OrderStatusPending && order.CourierUserID == 0,
		})
	}
	return result, nil
}

func (s *OrderService) notify(userID uint, notificationType string, bizID uint, title, content string) error {
	return s.messageRepo.CreateNotification(&model.Notification{
		UserID:    userID,
		Type:      notificationType,
		BizType:   notificationType,
		BizID:     bizID,
		Title:     title,
		Content:   content,
		Icon:      notificationIcon(notificationType),
		ActionURL: notificationActionURL(notificationType, bizID),
	})
}

func serviceTypeLabel(serviceType string) string {
	switch serviceType {
	case "express_pickup":
		return "快递代取"
	case "canteen_purchase":
		return "食堂代买"
	case "print_copy":
		return "打印复印"
	default:
		return "万能跑腿"
	}
}

func shortAddress(addr string) string {
	addr = strings.TrimSpace(addr)
	runes := []rune(addr)
	if len(runes) <= 12 {
		return addr
	}
	return string(runes[:12]) + "..."
}

func parseJSONStringArray(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return []string{}
	}
	return values
}

func humanizeCreatedAt(createdAt time.Time) string {
	diff := time.Since(createdAt)
	switch {
	case diff < time.Minute:
		return "刚刚"
	case diff < time.Hour:
		return strconv.Itoa(int(diff.Minutes())) + "分钟前"
	case diff < 24*time.Hour:
		return strconv.Itoa(int(diff.Hours())) + "小时前"
	default:
		return strconv.Itoa(int(diff.Hours()/24)) + "天前"
	}
}

func orderFinishedBizKey(orderID uint) string {
	return "order:finished:income:" + strconv.FormatUint(uint64(orderID), 10)
}

func notificationIcon(notificationType string) string {
	switch notificationType {
	case "order":
		return "order"
	case "promo":
		return "gift"
	default:
		return "notice"
	}
}

func notificationActionURL(notificationType string, bizID uint) string {
	if notificationType == "order" && bizID > 0 {
		return "/pages/order/detail?id=" + strconv.FormatUint(uint64(bizID), 10)
	}
	return "/pages/message/index"
}

func (s *OrderService) availableOrderActions(order *model.Order, uid uint, role string, payment *model.Payment) []string {
	actions := make([]string, 0, 4)
	if role == model.RoleUser && order.UserID == uid {
		if payment == nil || payment.Status == model.PaymentStatusUnpaid {
			actions = append(actions, "pay")
		}
		if order.Status == model.OrderStatusPending || order.Status == model.OrderStatusAssigned {
			actions = append(actions, "cancel")
		}
		if order.Status == model.OrderStatusDelivered {
			actions = append(actions, "confirm_finish")
		}
	}
	if role == model.RoleCourier {
		if order.Status == model.OrderStatusPending && order.CourierUserID == 0 {
			actions = append(actions, "accept")
		}
		if order.CourierUserID == uid {
			switch order.Status {
			case model.OrderStatusAssigned:
				actions = append(actions, "pick_up")
			case model.OrderStatusPickedUp:
				actions = append(actions, "deliver")
			case model.OrderStatusDelivered:
				actions = append(actions, "finish")
			}
		}
	}
	return actions
}

func applyNearbyCursor(items []map[string]interface{}, cursor string) []map[string]interface{} {
	cursor = strings.TrimSpace(cursor)
	if cursor == "" {
		return items
	}
	cursorDistance, cursorID, ok := parseNearbyCursor(cursor)
	if !ok {
		return items
	}
	filtered := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		itemDistance := item["distance_meter"].(int64)
		itemID := item["id"].(uint)
		if itemDistance > cursorDistance || (itemDistance == cursorDistance && itemID < cursorID) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func nextCursor(items []map[string]interface{}, end int) string {
	if end <= 0 || end > len(items) {
		return ""
	}
	last := items[end-1]
	return fmt.Sprintf("%d:%d", last["distance_meter"].(int64), last["id"].(uint))
}

func parseNearbyCursor(cursor string) (int64, uint, bool) {
	parts := strings.Split(strings.TrimSpace(cursor), ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	distance, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, 0, false
	}
	id, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return 0, 0, false
	}
	return distance, uint(id), true
}

func timelineSummary(events []model.OrderEvent) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(events))
	for _, item := range events {
		result = append(result, map[string]interface{}{
			"status":      item.ToStatus,
			"note":        item.Note,
			"created_at":  item.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			"display_text": statusLabel(item.ToStatus),
		})
	}
	return result
}

func statusLabel(status string) string {
	switch status {
	case model.OrderStatusPending:
		return "待接单"
	case model.OrderStatusAssigned:
		return "已接单"
	case model.OrderStatusPickedUp:
		return "已取件"
	case model.OrderStatusDelivered:
		return "已送达"
	case model.OrderStatusFinished:
		return "已完成"
	case model.OrderStatusCanceled:
		return "已取消"
	default:
		return status
	}
}

func maskPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if len(phone) < 7 {
		return phone
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}

func calcDistanceMeter(lat1, lng1, lat2, lng2 float64) float64 {
	if lat1 == 0 && lng1 == 0 {
		return 0
	}
	const earthRadius = 6371000.0
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) + math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}

func ensureOrderAccess(order *model.Order, uid uint, role string) error {
	switch role {
	case model.RoleUser:
		if order.UserID != uid {
			return model.ErrForbidden
		}
	case model.RoleCourier:
		if order.CourierUserID != 0 && order.CourierUserID != uid {
			return model.ErrForbidden
		}
	default:
		return model.ErrForbidden
	}
	return nil
}
