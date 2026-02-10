package repository

import (
	"context"
	"database/sql"

	"github.com/irvansindy/pm-backend-fiber/internal/domain/partner"
)

type partnerRepository struct {
	db *sql.DB
}

// compile-time check
var _ partner.PartnerRepository = (*partnerRepository)(nil)

func NewPartnerRepository(db *sql.DB) partner.PartnerRepository {
	return &partnerRepository{db: db}
}

// =========================
// Company Information
// =========================

func (r *partnerRepository) CreateCompany(
	ctx context.Context,
	data *partner.CompanyInformation,
) error {
	return nil
}

func (r *partnerRepository) UpdateCompany(
	ctx context.Context,
	data *partner.CompanyInformation,
) error {
	return nil
}

func (r *partnerRepository) FindCompanyByID(
	ctx context.Context,
	id int64,
) (*partner.CompanyInformation, error) {
	return nil, nil
}

func (r *partnerRepository) FindCompanyByUserID(
	ctx context.Context,
	userID int64,
) (*partner.CompanyInformation, error) {
	return nil, nil
}

func (r *partnerRepository) DeleteCompany(
	ctx context.Context,
	id int64,
) error {
	return nil
}

// =========================
// Address
// =========================

func (r *partnerRepository) CreateAddress(
	ctx context.Context,
	address *partner.CompanyAddress,
) error {
	return nil
}

func (r *partnerRepository) GetAddressesByPartnerID(
	ctx context.Context,
	partnerID int64,
) ([]partner.CompanyAddress, error) {
	return []partner.CompanyAddress{}, nil
}

func (r *partnerRepository) DeleteAddressesByPartnerID(
	ctx context.Context,
	partnerID int64,
) error {
	return nil
}

// =========================
// Contact
// =========================

func (r *partnerRepository) CreateContact(
	ctx context.Context,
	contact *partner.CompanyContact,
) error {
	return nil
}

func (r *partnerRepository) GetContactsByPartnerID(
	ctx context.Context,
	partnerID int64,
) ([]partner.CompanyContact, error) {
	return []partner.CompanyContact{}, nil
}

func (r *partnerRepository) DeleteContactsByPartnerID(
	ctx context.Context,
	partnerID int64,
) error {
	return nil
}

// =========================
// Liable Person
// =========================

func (r *partnerRepository) CreateLiablePerson(
	ctx context.Context,
	person *partner.CompanyLiablePerson,
) error {
	return nil
}

func (r *partnerRepository) GetLiablePersonsByPartnerID(
	ctx context.Context,
	partnerID int64,
) ([]partner.CompanyLiablePerson, error) {
	return []partner.CompanyLiablePerson{}, nil
}

func (r *partnerRepository) DeleteLiablePersonsByPartnerID(
	ctx context.Context,
	partnerID int64,
) error {
	return nil
}

// =========================
// Bank
// =========================

func (r *partnerRepository) CreateBank(
	ctx context.Context,
	bank *partner.CompanyBank,
) error {
	return nil
}

func (r *partnerRepository) GetBanksByPartnerID(
	ctx context.Context,
	partnerID int64,
) ([]partner.CompanyBank, error) {
	return []partner.CompanyBank{}, nil
}

func (r *partnerRepository) DeleteBanksByPartnerID(
	ctx context.Context,
	partnerID int64,
) error {
	return nil
}

// =========================
// Attachment
// =========================

func (r *partnerRepository) CreateAttachment(
	ctx context.Context,
	attachment *partner.CompanyAttachment,
) error {
	return nil
}

func (r *partnerRepository) GetAttachmentsByPartnerID(
	ctx context.Context,
	partnerID int64,
) ([]partner.CompanyAttachment, error) {
	return []partner.CompanyAttachment{}, nil
}

func (r *partnerRepository) DeleteAttachmentsByPartnerID(
	ctx context.Context,
	partnerID int64,
) error {
	return nil
}
