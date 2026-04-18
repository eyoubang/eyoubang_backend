package service

import (
	"errands-backend/internal/auth"
	"errands-backend/internal/infra"
	"errands-backend/internal/repository"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Services struct {
	User     *UserService
	Address  *AddressService
	Order    *OrderService
	Rider    *RiderService
	Payment  *PaymentService
	Message  *MessageService
	Review   *ReviewService
	System   *SystemService
	Wallet   *WalletService
	Portal   *PortalService
	Feedback *FeedbackService
}

type Deps struct {
	Repos     *repository.Repositories
	Redis     *redis.Client
	JWT       *auth.JWT
	Publisher infra.Publisher
	Logger    *zap.Logger
	Config    Config
}

type Config struct {
	UploadDir             string
	PaymentCallbackSecret string
}

func NewServices(deps Deps) *Services {
	wallet := NewWalletServiceWithOperation(deps.Repos.Wallet, deps.Repos.WalletOperation)
	return &Services{
		User:     NewUserService(deps.Repos.User, deps.JWT),
		Address:  NewAddressService(deps.Repos.Address),
		Order:    NewOrderService(deps.Repos.Order, deps.Repos.Rider, deps.Repos.User, deps.Repos.Payment, deps.Repos.Wallet, deps.Repos.Message),
		Rider:    NewRiderService(deps.Repos.Rider, deps.Repos.Order, deps.Repos.User),
		Payment:  NewPaymentService(deps.Repos.Payment, deps.Repos.Order, deps.Repos.Wallet, deps.Repos.Message, deps.Config),
		Message:  NewMessageService(deps.Repos.Message, deps.Repos.Order, deps.Repos.User, deps.Publisher),
		Review:   NewReviewService(deps.Repos.Review, deps.Repos.Order, deps.Repos.User),
		System:   NewSystemService(deps.Config),
		Wallet:   wallet,
		Portal:   NewPortalService(deps.Repos.User, deps.Repos.Order, deps.Repos.Rider, deps.Repos.Payment, wallet),
		Feedback: NewFeedbackService(deps.Repos.Feedback),
	}
}
