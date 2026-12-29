package anaf

import (
	"errors"
	"time"

	"github.com/madalinpopa/rokit/caen"
	"github.com/madalinpopa/rokit/county"
	"github.com/madalinpopa/rokit/cui"
)

var (
	ErrNotFound    = errors.New("anaf: company not found")
	ErrUnavailable = errors.New("anaf: company registry unavailable")
	ErrInvalidCUI  = errors.New("anaf: CUI is required")
)

type VATPayer string

const (
	VATPayerYes VATPayer = "yes"
	VATPayerNo  VATPayer = "no"
)

func (v VATPayer) Bool() (value, set bool) {
	return v == VATPayerYes, v != ""
}

type FiscalStatus string

const (
	FiscalStatusActive   FiscalStatus = "active"
	FiscalStatusInactive FiscalStatus = "inactive"
)

type Company struct {
	CUI                cui.CUI
	Name               string
	RegistrationNumber string
	CAENCode           caen.Code
	LegalForm          string
	RegistrationDate   time.Time
	County             county.County
	Locality           string
	Address            string
	VATPayer           VATPayer
	FiscalStatus       FiscalStatus
}
