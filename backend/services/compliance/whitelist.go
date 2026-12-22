// Package compliance manages off-chain transfer restriction lists that mirror
// the on-chain whitelist/blacklist rules in contracts/src/compliance.rs (#478).
package compliance

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// RuleType identifies a compliance list entry.
type RuleType string

const (
	RuleWhitelist RuleType = "whitelist"
	RuleBlacklist RuleType = "blacklist"
)

// ComplianceRule is a single whitelist or blacklist entry for an address.
type ComplianceRule struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Address   string    `gorm:"size:128;not null;uniqueIndex:idx_compliance_rule_address_type" json:"address"`
	RuleType  RuleType  `gorm:"size:16;not null;uniqueIndex:idx_compliance_rule_address_type" json:"rule_type"`
	Reason    string    `gorm:"size:255" json:"reason,omitempty"`
	CreatedBy uint      `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

// WhitelistService stores and queries compliance rules.
type WhitelistService struct {
	db *gorm.DB
}

// NewWhitelistService creates a whitelist service backed by db.
func NewWhitelistService(db *gorm.DB) *WhitelistService {
	return &WhitelistService{db: db}
}

// AutoMigrate creates the compliance_rules table when missing.
func (s *WhitelistService) AutoMigrate() error {
	return s.db.AutoMigrate(&ComplianceRule{})
}

func normalizeAddress(address string) (string, error) {
	addr := strings.TrimSpace(address)
	if addr == "" {
		return "", errors.New("address is required")
	}
	return addr, nil
}

func (s *WhitelistService) addRule(address string, ruleType RuleType, reason string, createdBy uint) (*ComplianceRule, error) {
	addr, err := normalizeAddress(address)
	if err != nil {
		return nil, err
	}

	var existing ComplianceRule
	err = s.db.Where("address = ? AND rule_type = ?", addr, ruleType).First(&existing).Error
	if err == nil {
		if reason != "" && existing.Reason != reason {
			existing.Reason = reason
			if saveErr := s.db.Save(&existing).Error; saveErr != nil {
				return nil, saveErr
			}
		}
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	rule := ComplianceRule{
		Address:   addr,
		RuleType:  ruleType,
		Reason:    reason,
		CreatedBy: createdBy,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.db.Create(&rule).Error; err != nil {
		return nil, fmt.Errorf("create %s rule: %w", ruleType, err)
	}
	return &rule, nil
}

func (s *WhitelistService) removeRule(address string, ruleType RuleType) error {
	addr, err := normalizeAddress(address)
	if err != nil {
		return err
	}
	return s.db.Where("address = ? AND rule_type = ?", addr, ruleType).Delete(&ComplianceRule{}).Error
}

func (s *WhitelistService) hasRule(address string, ruleType RuleType) (bool, error) {
	addr, err := normalizeAddress(address)
	if err != nil {
		return false, err
	}
	var count int64
	if err := s.db.Model(&ComplianceRule{}).
		Where("address = ? AND rule_type = ?", addr, ruleType).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// AddToWhitelist adds an address to the transfer whitelist.
func (s *WhitelistService) AddToWhitelist(address, reason string, actorID uint) (*ComplianceRule, error) {
	return s.addRule(address, RuleWhitelist, reason, actorID)
}

// RemoveFromWhitelist removes an address from the transfer whitelist.
func (s *WhitelistService) RemoveFromWhitelist(address string) error {
	return s.removeRule(address, RuleWhitelist)
}

// IsWhitelisted reports whether address is on the whitelist.
func (s *WhitelistService) IsWhitelisted(address string) (bool, error) {
	return s.hasRule(address, RuleWhitelist)
}

// AddToBlacklist adds a sanctioned address to the blacklist.
func (s *WhitelistService) AddToBlacklist(address, reason string, actorID uint) (*ComplianceRule, error) {
	return s.addRule(address, RuleBlacklist, reason, actorID)
}

// RemoveFromBlacklist removes an address from the blacklist.
func (s *WhitelistService) RemoveFromBlacklist(address string) error {
	return s.removeRule(address, RuleBlacklist)
}

// IsBlacklisted reports whether address is on the blacklist.
func (s *WhitelistService) IsBlacklisted(address string) (bool, error) {
	return s.hasRule(address, RuleBlacklist)
}

// IsTransferAllowed checks the off-chain blacklist for both sides of a transfer.
// On-chain whitelist enforcement is handled by the asset token contract.
func (s *WhitelistService) IsTransferAllowed(from, to string) (bool, error) {
	fromBlocked, err := s.IsBlacklisted(from)
	if err != nil {
		return false, err
	}
	if fromBlocked {
		return false, nil
	}
	toBlocked, err := s.IsBlacklisted(to)
	if err != nil {
		return false, err
	}
	return !toBlocked, nil
}

// ListWhitelist returns every whitelist entry, newest first.
func (s *WhitelistService) ListWhitelist() ([]ComplianceRule, error) {
	return s.listByType(RuleWhitelist)
}

// ListBlacklist returns every blacklist entry, newest first.
func (s *WhitelistService) ListBlacklist() ([]ComplianceRule, error) {
	return s.listByType(RuleBlacklist)
}

func (s *WhitelistService) listByType(ruleType RuleType) ([]ComplianceRule, error) {
	var rules []ComplianceRule
	if err := s.db.Where("rule_type = ?", ruleType).Order("created_at desc").Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}
