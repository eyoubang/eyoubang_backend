package service

import (
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"fmt"
	"strings"
	"time"
)

type WalletService struct {
	repo          *repository.WalletRepository
	operationRepo *repository.WalletOperationRepository
}

type WalletSummary struct {
	BalanceFen       int64  `json:"balance_fen"`
	BalanceYuan      string `json:"balance_yuan"`
	TotalIncomeFen   int64  `json:"total_income_fen"`
	TotalIncomeYuan  string `json:"total_income_yuan"`
	TotalExpenseFen  int64  `json:"total_expense_fen"`
	TotalExpenseYuan string `json:"total_expense_yuan"`
	WithdrawnFen     int64  `json:"withdrawn_fen"`
	WithdrawnYuan    string `json:"withdrawn_yuan"`
	CanRecharge      bool   `json:"can_recharge"`
	CanWithdraw      bool   `json:"can_withdraw"`
}

type WalletTransactionItem struct {
	ID             uint   `json:"id"`
	Type           string `json:"type"`
	Title          string `json:"title"`
	AmountFen      int64  `json:"amount_fen"`
	AmountYuan     string `json:"amount_yuan"`
	Direction      string `json:"direction"`
	RelatedOrderID uint   `json:"related_order_id"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

type WalletOperationItem struct {
	ID            uint   `json:"id"`
	BizNo         string `json:"biz_no"`
	BizKey        string `json:"biz_key"`
	Type          string `json:"type"`
	AmountFen     int64  `json:"amount_fen"`
	AmountYuan    string `json:"amount_yuan"`
	Status        string `json:"status"`
	Channel       string `json:"channel"`
	TransactionID uint   `json:"transaction_id"`
	CompletedAt   string `json:"completed_at"`
}

func NewWalletService(repo *repository.WalletRepository) *WalletService {
	return &WalletService{repo: repo}
}

func NewWalletServiceWithOperation(repo *repository.WalletRepository, operationRepo *repository.WalletOperationRepository) *WalletService {
	return &WalletService{repo: repo, operationRepo: operationRepo}
}

func (s *WalletService) Summary(userID uint) (*WalletSummary, error) {
	totalIncomeFen, err := s.repo.SumAmountByUserIDAndTypes(userID, model.WalletTransactionTypeIncome)
	if err != nil {
		return nil, err
	}
	totalExpenseFen, err := s.repo.SumAmountByUserIDAndTypes(userID, model.WalletTransactionTypeExpense)
	if err != nil {
		return nil, err
	}
	totalRechargeFen, err := s.repo.SumAmountByUserIDAndTypes(userID, model.WalletTransactionTypeRecharge)
	if err != nil {
		return nil, err
	}
	totalWithdrawFen, err := s.repo.SumAmountByUserIDAndTypes(userID, model.WalletTransactionTypeWithdraw)
	if err != nil {
		return nil, err
	}
	balanceFen := totalIncomeFen + totalRechargeFen - totalExpenseFen - totalWithdrawFen
	return &WalletSummary{
		BalanceFen:       balanceFen,
		BalanceYuan:      fenToYuan(balanceFen),
		TotalIncomeFen:   totalIncomeFen,
		TotalIncomeYuan:  fenToYuan(totalIncomeFen),
		TotalExpenseFen:  totalExpenseFen,
		TotalExpenseYuan: fenToYuan(totalExpenseFen),
		WithdrawnFen:     totalWithdrawFen,
		WithdrawnYuan:    fenToYuan(totalWithdrawFen),
		CanRecharge:      true,
		CanWithdraw:      balanceFen > 0,
	}, nil
}

func (s *WalletService) Transactions(userID uint, txnType string, page, size int) (map[string]interface{}, error) {
	if err := validateWalletTxnType(txnType); err != nil {
		return nil, err
	}
	list, err := s.repo.ListByUserID(userID, txnType, page, size)
	if err != nil {
		return nil, err
	}
	items := make([]WalletTransactionItem, 0, len(list))
	for _, txn := range list {
		items = append(items, WalletTransactionItem{
			ID:             txn.ID,
			Type:           txn.Type,
			Title:          txn.Title,
			AmountFen:      txn.AmountFen,
			AmountYuan:     fenToYuan(txn.AmountFen),
			Direction:      txn.Direction,
			RelatedOrderID: txn.RelatedOrderID,
			Status:         txn.Status,
			CreatedAt:      txn.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	return map[string]interface{}{
		"list":     items,
		"page":     page,
		"size":     size,
		"has_more": len(list) == size,
	}, nil
}

func (s *WalletService) Operations(userID uint, opType string, page, size int) (map[string]interface{}, error) {
	if err := validateWalletOperationType(opType); err != nil {
		return nil, err
	}
	if s.operationRepo == nil {
		return map[string]interface{}{
			"list":     []WalletOperationItem{},
			"page":     page,
			"size":     size,
			"has_more": false,
		}, nil
	}
	list, err := s.operationRepo.ListByUserID(userID, opType, page, size)
	if err != nil {
		return nil, err
	}
	items := make([]WalletOperationItem, 0, len(list))
	for _, item := range list {
		items = append(items, WalletOperationItem{
			ID:            item.ID,
			BizNo:         item.BizNo,
			BizKey:        item.BizKey,
			Type:          item.Type,
			AmountFen:     item.AmountFen,
			AmountYuan:    fenToYuan(item.AmountFen),
			Status:        item.Status,
			Channel:       item.Channel,
			TransactionID: item.TransactionID,
			CompletedAt:   item.CompletedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	return map[string]interface{}{
		"list":     items,
		"page":     page,
		"size":     size,
		"has_more": len(list) == size,
	}, nil
}

func (s *WalletService) OperationDetail(userID, id uint) (map[string]interface{}, error) {
	if s.operationRepo == nil {
		return nil, model.ErrNotFound
	}
	operation, err := s.operationRepo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	result := map[string]interface{}{
		"id":             operation.ID,
		"biz_no":         operation.BizNo,
		"biz_key":        operation.BizKey,
		"type":           operation.Type,
		"amount_fen":     operation.AmountFen,
		"amount_yuan":    fenToYuan(operation.AmountFen),
		"status":         operation.Status,
		"channel":        operation.Channel,
		"transaction_id": operation.TransactionID,
		"completed_at":   operation.CompletedAt.Format("2006-01-02T15:04:05Z07:00"),
		"created_at":     operation.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if operation.TransactionID > 0 {
		if txn, txnErr := s.repo.FindByID(operation.TransactionID); txnErr == nil {
			result["transaction"] = map[string]interface{}{
				"id":               txn.ID,
				"type":             txn.Type,
				"title":            txn.Title,
				"amount_fen":       txn.AmountFen,
				"amount_yuan":      fenToYuan(txn.AmountFen),
				"direction":        txn.Direction,
				"status":           txn.Status,
				"related_order_id": txn.RelatedOrderID,
				"created_at":       txn.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			}
		}
	}
	return result, nil
}

func (s *WalletService) Recharge(userID uint, amountFen int64, bizKey string) (map[string]interface{}, error) {
	if amountFen <= 0 {
		return nil, badRequestf("amount_fen must be greater than 0")
	}
	bizKey = normalizeWalletBizKey(bizKey, model.WalletOperationTypeRecharge, userID, amountFen)
	if s.operationRepo != nil {
		if existing, err := s.operationRepo.FindByBizKey(bizKey); err == nil {
			txn, txnErr := s.repo.FindByBizKey(bizKey)
			if txnErr != nil {
				return nil, txnErr
			}
			return walletOperationResult(existing, txn), nil
		}
	}
	txn := &model.WalletTransaction{
		UserID:    userID,
		Type:      model.WalletTransactionTypeRecharge,
		Title:     "余额充值",
		AmountFen: amountFen,
		Direction: "in",
		Status:    model.WalletTransactionStatusSuccess,
		BizKey:    bizKey,
	}
	if err := s.repo.CreateIfAbsent(txn); err != nil {
		return nil, err
	}
	txn, err := s.repo.FindByBizKey(bizKey)
	if err != nil {
		return nil, err
	}
	operation := &model.WalletOperation{
		UserID:        userID,
		BizNo:         walletBizNo(model.WalletOperationTypeRecharge),
		BizKey:        bizKey,
		Type:          model.WalletOperationTypeRecharge,
		AmountFen:     amountFen,
		Status:        model.WalletOperationStatusSuccess,
		Channel:       "wallet_balance",
		TransactionID: txn.ID,
		CompletedAt:   time.Now(),
	}
	if s.operationRepo != nil {
		if err := s.operationRepo.Create(operation); err != nil {
			if existing, findErr := s.operationRepo.FindByBizKey(bizKey); findErr == nil {
				operation = existing
			} else {
				return nil, err
			}
		}
	}
	return walletOperationResult(operation, txn), nil
}

func (s *WalletService) Withdraw(userID uint, amountFen int64, bizKey string) (map[string]interface{}, error) {
	if amountFen <= 0 {
		return nil, badRequestf("amount_fen must be greater than 0")
	}
	bizKey = normalizeWalletBizKey(bizKey, model.WalletOperationTypeWithdraw, userID, amountFen)
	if s.operationRepo != nil {
		if existing, err := s.operationRepo.FindByBizKey(bizKey); err == nil {
			txn, txnErr := s.repo.FindByBizKey(bizKey)
			if txnErr != nil {
				return nil, txnErr
			}
			return walletOperationResult(existing, txn), nil
		}
	}
	summary, err := s.Summary(userID)
	if err != nil {
		return nil, err
	}
	if summary.BalanceFen < amountFen {
		return nil, conflictf("insufficient wallet balance")
	}
	txn := &model.WalletTransaction{
		UserID:    userID,
		Type:      model.WalletTransactionTypeWithdraw,
		Title:     "提现到微信",
		AmountFen: amountFen,
		Direction: "out",
		Status:    model.WalletTransactionStatusSuccess,
		BizKey:    bizKey,
	}
	if err := s.repo.CreateIfAbsent(txn); err != nil {
		return nil, err
	}
	txn, err = s.repo.FindByBizKey(bizKey)
	if err != nil {
		return nil, err
	}
	operation := &model.WalletOperation{
		UserID:        userID,
		BizNo:         walletBizNo(model.WalletOperationTypeWithdraw),
		BizKey:        bizKey,
		Type:          model.WalletOperationTypeWithdraw,
		AmountFen:     amountFen,
		Status:        model.WalletOperationStatusSuccess,
		Channel:       "wechat",
		TransactionID: txn.ID,
		CompletedAt:   time.Now(),
	}
	if s.operationRepo != nil {
		if err := s.operationRepo.Create(operation); err != nil {
			if existing, findErr := s.operationRepo.FindByBizKey(bizKey); findErr == nil {
				operation = existing
			} else {
				return nil, err
			}
		}
	}
	return walletOperationResult(operation, txn), nil
}

func validateWalletTxnType(txnType string) error {
	txnType = strings.TrimSpace(txnType)
	switch txnType {
	case "", "all",
		model.WalletTransactionTypeIncome,
		model.WalletTransactionTypeExpense,
		model.WalletTransactionTypeRecharge,
		model.WalletTransactionTypeWithdraw:
		return nil
	default:
		return badRequestf("unsupported wallet transaction type")
	}
}

func validateWalletOperationType(opType string) error {
	opType = strings.TrimSpace(opType)
	switch opType {
	case "", "all", model.WalletOperationTypeRecharge, model.WalletOperationTypeWithdraw:
		return nil
	default:
		return badRequestf("unsupported wallet operation type")
	}
}

func fenToYuan(amountFen int64) string {
	return fmt.Sprintf("%.2f", float64(amountFen)/100)
}

func normalizeWalletBizKey(bizKey, opType string, userID uint, amountFen int64) string {
	bizKey = strings.TrimSpace(bizKey)
	if bizKey != "" {
		return bizKey
	}
	return fmt.Sprintf("wallet:%s:%d:%d:%d", opType, userID, amountFen, time.Now().UnixNano())
}

func walletBizNo(opType string) string {
	return fmt.Sprintf("%s_%d", opType, time.Now().UnixNano())
}

func walletOperationResult(operation *model.WalletOperation, txn *model.WalletTransaction) map[string]interface{} {
	return map[string]interface{}{
		"operation":   operation,
		"transaction": txn,
	}
}
