package partner

import "context"

// PartnerRepository adalah kontrak akses data
// Implementasinya ada di layer infrastructure
type PartnerRepository interface {

	// =========================
	// Company Information
	// =========================

	CreateCompany(ctx context.Context, data *CompanyInformation) error
	UpdateCompany(ctx context.Context, data *CompanyInformation) error
	FindCompanyByID(ctx context.Context, id int64) (*CompanyInformation, error)
	FindCompanyByUserID(ctx context.Context, userID int64) (*CompanyInformation, error)
	DeleteCompany(ctx context.Context, id int64) error

	// =========================
	// Address
	// =========================

	CreateAddress(ctx context.Context, address *CompanyAddress) error
	GetAddressesByPartnerID(ctx context.Context, partnerID int64) ([]CompanyAddress, error)
	DeleteAddressesByPartnerID(ctx context.Context, partnerID int64) error

	// =========================
	// Contact
	// =========================

	CreateContact(ctx context.Context, contact *CompanyContact) error
	GetContactsByPartnerID(ctx context.Context, partnerID int64) ([]CompanyContact, error)
	DeleteContactsByPartnerID(ctx context.Context, partnerID int64) error

	// =========================
	// Liable Person
	// =========================

	CreateLiablePerson(ctx context.Context, person *CompanyLiablePerson) error
	GetLiablePersonsByPartnerID(ctx context.Context, partnerID int64) ([]CompanyLiablePerson, error)
	DeleteLiablePersonsByPartnerID(ctx context.Context, partnerID int64) error

	// =========================
	// Bank
	// =========================

	CreateBank(ctx context.Context, bank *CompanyBank) error
	GetBanksByPartnerID(ctx context.Context, partnerID int64) ([]CompanyBank, error)
	DeleteBanksByPartnerID(ctx context.Context, partnerID int64) error

	// =========================
	// Attachment
	// =========================

	CreateAttachment(ctx context.Context, attachment *CompanyAttachment) error
	GetAttachmentsByPartnerID(ctx context.Context, partnerID int64) ([]CompanyAttachment, error)
	DeleteAttachmentsByPartnerID(ctx context.Context, partnerID int64) error
}
