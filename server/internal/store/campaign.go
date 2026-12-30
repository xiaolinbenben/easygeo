package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"fullstack-app-template/server/internal/model"
	"gorm.io/gorm"
)

const campaignListLimit = 100

var (
	ErrAmountMismatch = errors.New("支付金额不一致")
	ErrNotPaid        = errors.New("订单未付款")
)

type CampaignStore struct {
	db *gorm.DB
}

func NewCampaignStore(db *gorm.DB) CampaignStore {
	return CampaignStore{db: db}
}

func (s CampaignStore) Create(ctx context.Context, row *model.Campaign) error {
	return s.db.WithContext(ctx).Create(row).Error
}

func (s CampaignStore) ByPublicCode(ctx context.Context, code string) (model.Campaign, error) {
	var row model.Campaign
	err := s.db.WithContext(ctx).Where("public_code = ?", code).First(&row).Error
	return row, err
}

func (s CampaignStore) ByOutTradeNo(ctx context.Context, outTradeNo string) (model.Campaign, error) {
	var row model.Campaign
	err := s.db.WithContext(ctx).Where("out_trade_no = ?", outTradeNo).First(&row).Error
	return row, err
}

func (s CampaignStore) List(ctx context.Context) ([]model.Campaign, error) {
	rows := []model.Campaign{}
	err := s.db.WithContext(ctx).Order("id desc").Limit(campaignListLimit).Find(&rows).Error
	return rows, err
}

// MarkPaid 按支付宝订单号把待付款订单标成已付款。重复通知保持已付款。
func (s CampaignStore) MarkPaid(ctx context.Context, outTradeNo, alipayTradeNo string, amountCents int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row model.Campaign
		err := tx.Where("out_trade_no = ?", outTradeNo).First(&row).Error
		if err != nil {
			return err
		}
		if row.AmountCents != amountCents {
			return ErrAmountMismatch
		}
		if row.Status == model.CampaignPaid {
			return nil
		}
		now := time.Now()
		return tx.Model(&row).Updates(map[string]any{
			"status":          model.CampaignPaid,
			"alipay_trade_no": alipayTradeNo,
			"paid_at":         now,
		}).Error
	})
}

func (s CampaignStore) UpdateEffect(ctx context.Context, id uint, views, citations int64, note string) error {
	if id == 0 {
		return gorm.ErrRecordNotFound
	}
	var row model.Campaign
	if err := s.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return err
	}
	if row.Status != model.CampaignPaid {
		return ErrNotPaid
	}
	return s.db.WithContext(ctx).Model(&row).Updates(map[string]any{
		"ai_view_count":     views,
		"ai_citation_count": citations,
		"effect_note":       note,
	}).Error
}

func (s CampaignStore) UpdateContact(ctx context.Context, code, contactType, contactValue string) error {
	var row model.Campaign
	if err := s.db.WithContext(ctx).Where("public_code = ?", code).First(&row).Error; err != nil {
		return err
	}
	if row.Status != model.CampaignPaid {
		return ErrNotPaid
	}
	return s.db.WithContext(ctx).Model(&row).Updates(map[string]any{
		"contact_type":  contactType,
		"contact_value": contactValue,
	}).Error
}

func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "unique constraint failed")
}
