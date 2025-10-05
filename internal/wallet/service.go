package wallet

import "github.com/google/uuid"

type WalletService interface {
	Create(w *Wallet) (Wallet, error)
	Read(id uuid.UUID) (Wallet, error)
	Update(w *Wallet) (Wallet, error)
	Delete(id uuid.UUID) error
}



