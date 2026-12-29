package anaf

import (
	"encoding/json/jsontext"
	"strings"
	"time"

	"github.com/madalinpopa/rokit/caen"
	"github.com/madalinpopa/rokit/county"
	"github.com/madalinpopa/rokit/cui"
	"github.com/madalinpopa/rokit/rotext"
)

type lookupRequest struct {
	CUI  int64  `json:"cui"`
	Date string `json:"data"`
}

type lookupResponse struct {
	Found    []foundCompany   `json:"found"`
	NotFound []jsontext.Value `json:"notFound"`
}

type foundCompany struct {
	General        generalData      `json:"date_generale"`
	VAT            vatRegistration  `json:"inregistrare_scop_Tva"`
	Inactive       inactiveStatus   `json:"stare_inactiv"`
	Office         registeredOffice `json:"adresa_sediu_social"`
	FiscalDomicile fiscalDomicile   `json:"adresa_domiciliu_fiscal"`
}

type generalData struct {
	CUI                jsontext.Value `json:"cui"`
	Name               string         `json:"denumire"`
	Address            string         `json:"adresa"`
	RegistrationNumber string         `json:"nrRegCom"`
	CAENCode           string         `json:"cod_CAEN"`
	LegalForm          string         `json:"forma_juridica"`
	RegistrationDate   string         `json:"data_inregistrare"`
}

type vatRegistration struct {
	Payer *bool `json:"scpTVA"`
}

type inactiveStatus struct {
	Inactive           bool   `json:"statusInactivi"`
	DeregistrationDate string `json:"dataRadiere"`
}

type registeredOffice struct {
	Street     string `json:"sdenumire_Strada"`
	Number     string `json:"snumar_Strada"`
	Locality   string `json:"sdenumire_Localitate"`
	County     string `json:"sdenumire_Judet"`
	CountyCode string `json:"scod_JudetAuto"`
	Details    string `json:"sdetalii_Adresa"`
}

type fiscalDomicile struct {
	Street     string `json:"ddenumire_Strada"`
	Number     string `json:"dnumar_Strada"`
	Locality   string `json:"ddenumire_Localitate"`
	County     string `json:"ddenumire_Judet"`
	CountyCode string `json:"dcod_JudetAuto"`
	Details    string `json:"ddetalii_Adresa"`
}

type location struct {
	Street     string
	Number     string
	Locality   string
	County     string
	CountyCode string
	Details    string
}

func (c foundCompany) company(id cui.CUI) Company {
	profile := Company{
		Name:               rotext.Normalize(c.General.Name),
		CUI:                id,
		RegistrationNumber: rotext.Normalize(c.General.RegistrationNumber),
		LegalForm:          rotext.Normalize(c.General.LegalForm),
		FiscalStatus:       FiscalStatusActive,
	}
	if code, err := caen.Parse(rotext.Normalize(c.General.CAENCode)); err == nil {
		profile.CAENCode = code
	}
	if date, err := time.ParseInLocation(time.DateOnly, rotext.Normalize(c.General.RegistrationDate), time.UTC); err == nil {
		profile.RegistrationDate = date
	}
	if c.VAT.Payer != nil {
		profile.VATPayer = VATPayerNo
		if *c.VAT.Payer {
			profile.VATPayer = VATPayerYes
		}
	}
	if c.Inactive.Inactive || rotext.Normalize(c.Inactive.DeregistrationDate) != "" {
		profile.FiscalStatus = FiscalStatusInactive
	}
	switch office, fiscal := location(c.Office), location(c.FiscalDomicile); {
	case !office.empty():
		office.apply(&profile)
	case !fiscal.empty():
		fiscal.apply(&profile)
	default:
		profile.Address = rotext.Normalize(c.General.Address)
	}
	return profile
}

func (l location) empty() bool {
	return rotext.Normalize(l.Street) == "" &&
		rotext.Normalize(l.Locality) == "" &&
		rotext.Normalize(l.County) == "" &&
		rotext.Normalize(l.CountyCode) == ""
}

func (l location) apply(profile *Company) {
	profile.County, _ = county.Match(l.CountyCode, l.County)
	profile.Locality = rotext.Normalize(l.Locality)
	street := rotext.Normalize(l.Street)
	if number := rotext.Normalize(l.Number); number != "" {
		street = strings.TrimSpace(street + " nr. " + number)
	}
	var parts []string
	for _, part := range []string{street, rotext.Normalize(l.Details)} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	profile.Address = strings.Join(parts, ", ")
}
