package repository

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Repositories struct {
	User    *UserRepository
	Address *AddressRepository
	Order   *OrderRepository
	Rider   *RiderRepository
	Payment *PaymentRepository
	Message *MessageRepository
	Review  *ReviewRepository
	Wallet  *WalletRepository
	WalletOperation *WalletOperationRepository
	Feedback *FeedbackRepository
}

func NewRepositories(db *gorm.DB, redis *redis.Client) *Repositories {
	return &Repositories{
		User:    NewUserRepository(db),
		Address: NewAddressRepository(db),
		Order:   NewOrderRepository(db, redis),
		Rider:   NewRiderRepository(db, redis),
		Payment: NewPaymentRepository(db),
		Message: NewMessageRepository(db),
		Review:  NewReviewRepository(db),
		Wallet:  NewWalletRepository(db),
		WalletOperation: NewWalletOperationRepository(db),
		Feedback: NewFeedbackRepository(db),
	}
}
