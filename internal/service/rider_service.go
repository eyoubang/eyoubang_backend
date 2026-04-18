package service

import (
	"context"
	"errors"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

type RiderService struct {
	repo      *repository.RiderRepository
	orderRepo *repository.OrderRepository
	userRepo  *repository.UserRepository
}

func NewRiderService(repo *repository.RiderRepository, orderRepo *repository.OrderRepository, userRepo *repository.UserRepository) *RiderService {
	return &RiderService{repo: repo, orderRepo: orderRepo, userRepo: userRepo}
}

func (s *RiderService) UpsertProfile(cp *model.CourierProfile) error {
	cp.RealName = strings.TrimSpace(cp.RealName)
	cp.IDCard = strings.TrimSpace(cp.IDCard)
	cp.Certificate = strings.TrimSpace(cp.Certificate)
	if cp.RealName == "" || cp.IDCard == "" {
		return badRequestf("real_name and id_card are required")
	}
	if len(cp.RealName) > 100 || len(cp.IDCard) > 64 || len(cp.Certificate) > 255 {
		return badRequestf("courier profile fields are too long")
	}
	existing, err := s.repo.FindProfileByUserID(cp.UserID)
	if err == nil {
		cp.ID = existing.ID
		cp.Online = existing.Online
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return s.repo.UpsertProfile(cp)
}

func (s *RiderService) GetProfile(uid uint) (*model.CourierProfile, error) {
	return s.repo.FindProfileByUserID(uid)
}

func (s *RiderService) SetOnline(uid uint, online bool) error {
	if _, err := s.repo.FindProfileByUserID(uid); err != nil {
		return err
	}
	return s.repo.SetOnline(uid, online)
}

func (s *RiderService) ReportLocation(uid uint, lat, lng float64) error {
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return badRequestf("invalid latitude or longitude")
	}
	if _, err := s.repo.FindProfileByUserID(uid); err != nil {
		return err
	}
	return s.repo.UpdateLocation(context.Background(), uid, lat, lng)
}

func (s *RiderService) GetLocation(uid uint) (float64, float64, error) {
	return s.repo.GetLocation(context.Background(), uid)
}

func (s *RiderService) StatsOverview(uid uint) (map[string]interface{}, error) {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	nextMonth := monthStart.AddDate(0, 1, 0)
	monthOrderCount, err := s.orderRepo.CountByCourierIDWithin(uid, monthStart, nextMonth, model.OrderStatusDelivered, model.OrderStatusFinished)
	if err != nil {
		return nil, err
	}
	monthIncomeFen, err := s.orderRepo.SumAmountByCourierIDWithin(uid, monthStart, nextMonth, model.OrderStatusDelivered, model.OrderStatusFinished)
	if err != nil {
		return nil, err
	}
	totalOrderCount, err := s.orderRepo.CountByCourierIDAndStatuses(uid, model.OrderStatusDelivered, model.OrderStatusFinished)
	if err != nil {
		return nil, err
	}
	totalIncomeFen, err := s.orderRepo.SumAmountByCourierID(uid, model.OrderStatusDelivered, model.OrderStatusFinished)
	if err != nil {
		return nil, err
	}
	totalAssignedCount, err := s.orderRepo.CountByCourierID(uid)
	if err != nil {
		return nil, err
	}
	completionRate := 0.0
	if totalAssignedCount > 0 {
		completionRate = float64(totalOrderCount) * 100 / float64(totalAssignedCount)
	}
	user, err := s.userRepo.FindByID(uid)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"month_order_count": monthOrderCount,
		"month_income_fen":  monthIncomeFen,
		"month_income_yuan": fenToYuan(monthIncomeFen),
		"avg_rating":        user.Score,
		"total_order_count": totalOrderCount,
		"total_income_fen":  totalIncomeFen,
		"total_income_yuan": fenToYuan(totalIncomeFen),
		"completion_rate":   round1(completionRate),
	}, nil
}

func (s *RiderService) StatsTrend(uid uint, days int, dimension string) (map[string]interface{}, error) {
	if days <= 0 {
		days = 7
	}
	if dimension == "" {
		dimension = "orders"
	}
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(days - 1))
	stats, err := s.orderRepo.DailyStatsByCourierID(uid, from, model.OrderStatusDelivered, model.OrderStatusFinished)
	if err != nil {
		return nil, err
	}
	dataMap := make(map[string]repository.CourierDailyStat, len(stats))
	for _, item := range stats {
		dataMap[item.Day] = item
	}
	points := make([]map[string]interface{}, 0, days)
	for i := 0; i < days; i++ {
		day := from.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		item := dataMap[key]
		points = append(points, map[string]interface{}{
			"date":        key,
			"label":       weekdayLabel(day.Weekday()),
			"order_count": item.OrderCount,
			"income_fen":  item.IncomeFen,
		})
	}
	return map[string]interface{}{
		"dimension": dimension,
		"points":    points,
	}, nil
}

func (s *RiderService) StatsMonthly(uid uint, limit int) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 12
	}
	stats, err := s.orderRepo.MonthlyStatsByCourierID(uid, limit, model.OrderStatusDelivered, model.OrderStatusFinished)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, 0, len(stats))
	for _, item := range stats {
		result = append(result, map[string]interface{}{
			"month":       item.Month,
			"order_count": item.OrderCount,
			"income_fen":  item.IncomeFen,
			"income_yuan": fenToYuan(item.IncomeFen),
		})
	}
	return result, nil
}

func (s *RiderService) AchievementSummary(uid uint) (map[string]interface{}, error) {
	completed, err := s.orderRepo.CountByCourierIDAndStatuses(uid, model.OrderStatusDelivered, model.OrderStatusFinished)
	if err != nil {
		return nil, err
	}
	level, currentExp, nextLevelExp := calcLevel(completed)
	items := buildAchievements(completed)
	locked := 0
	unlocked := 0
	for _, item := range items {
		if item["status"] == "unlocked" {
			unlocked++
		} else {
			locked++
		}
	}
	total := unlocked + locked
	completionRate := 0
	if total > 0 {
		completionRate = unlocked * 100 / total
	}
	return map[string]interface{}{
		"level":           level,
		"badge_name":      badgeName(level),
		"current_exp":     currentExp,
		"next_level_exp":  nextLevelExp,
		"unlocked_count":  unlocked,
		"locked_count":    locked,
		"completion_rate": completionRate,
	}, nil
}

func (s *RiderService) Achievements(uid uint, status string, page, size int) ([]map[string]interface{}, error) {
	completed, err := s.orderRepo.CountByCourierIDAndStatuses(uid, model.OrderStatusDelivered, model.OrderStatusFinished)
	if err != nil {
		return nil, err
	}
	items := buildAchievements(completed)
	filtered := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if status == "" || status == "all" || item["status"] == status {
			filtered = append(filtered, item)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i]["id"].(int) < filtered[j]["id"].(int)
	})
	start := (page - 1) * size
	if start >= len(filtered) {
		return []map[string]interface{}{}, nil
	}
	end := start + size
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], nil
}

func buildAchievements(completed int64) []map[string]interface{} {
	type definition struct {
		ID          int
		Code        string
		Name        string
		Icon        string
		Description string
		Target      int64
	}
	defs := []definition{
		{ID: 1, Code: "first_order", Name: "初出茅庐", Icon: "first-order", Description: "完成第1笔订单", Target: 1},
		{ID: 2, Code: "ten_orders", Name: "小有成就", Icon: "ten-orders", Description: "累计完成10笔订单", Target: 10},
		{ID: 3, Code: "fifty_orders", Name: "跑腿达人", Icon: "fifty-orders", Description: "累计完成50笔订单", Target: 50},
		{ID: 4, Code: "hundred_orders", Name: "百单王者", Icon: "hundred-orders", Description: "累计完成100笔订单", Target: 100},
		{ID: 5, Code: "double_hundred", Name: "双百冲刺", Icon: "double-hundred", Description: "累计完成200笔订单", Target: 200},
		{ID: 6, Code: "half_k", Name: "半千里程碑", Icon: "half-k", Description: "累计完成500笔订单", Target: 500},
	}
	items := make([]map[string]interface{}, 0, len(defs))
	for _, def := range defs {
		status := "locked"
		var unlockedAt interface{}
		if completed >= def.Target {
			status = "unlocked"
			unlockedAt = time.Now().Format("2006-01-02T15:04:05Z07:00")
		}
		items = append(items, map[string]interface{}{
			"id":               def.ID,
			"code":             def.Code,
			"name":             def.Name,
			"icon":             def.Icon,
			"status":           status,
			"description":      def.Description,
			"unlocked_at":      unlockedAt,
			"progress_current": minInt64(completed, def.Target),
			"progress_target":  def.Target,
		})
	}
	return items
}

func calcLevel(completed int64) (int, int64, int64) {
	exp := completed * 5
	thresholds := []int64{0, 50, 150, 300, 500, 1000, 1600}
	level := 1
	next := thresholds[1]
	for i := 1; i < len(thresholds); i++ {
		if exp >= thresholds[i] {
			level = i + 1
			if i+1 < len(thresholds) {
				next = thresholds[i+1]
			} else {
				next = thresholds[i]
			}
		}
	}
	return level, exp, next
}

func badgeName(level int) string {
	switch {
	case level >= 6:
		return "钻石跑腿"
	case level >= 5:
		return "金牌跑腿"
	case level >= 4:
		return "银牌跑腿"
	case level >= 3:
		return "成长跑腿"
	default:
		return "新手跑腿"
	}
}

func weekdayLabel(day time.Weekday) string {
	labels := map[time.Weekday]string{
		time.Sunday:    "周日",
		time.Monday:    "周一",
		time.Tuesday:   "周二",
		time.Wednesday: "周三",
		time.Thursday:  "周四",
		time.Friday:    "周五",
		time.Saturday:  "周六",
	}
	return labels[day]
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}
