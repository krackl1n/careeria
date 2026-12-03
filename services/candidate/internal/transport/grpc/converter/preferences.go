package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func preferencesInput(d *pb.CareerPreferenceDetails) (preferences.CareerPlan, error) {
	if d == nil {
		return preferences.CareerPlan{}, domain.ErrInvalid
	}

	out := preferences.CareerPlan{
		DesiredRoles:       append([]string(nil), d.DesiredRoles...),
		PreferredLocations: append([]string(nil), d.PreferredLocations...),
		WillingToRelocate:  value.Clone(d.WillingToRelocate),
	}
	for _, v := range d.SeniorityLevels {
		name, err := enumName(int32(v), pb.SeniorityLevel_name, "SENIORITY_LEVEL_", false)
		if err != nil {
			return preferences.CareerPlan{}, err
		}

		out.SeniorityLevels = append(out.SeniorityLevels, name)
	}

	for _, v := range d.EmploymentTypes {
		name, err := enumName(int32(v), pb.EmploymentType_name, "EMPLOYMENT_TYPE_", false)
		if err != nil {
			return preferences.CareerPlan{}, err
		}

		out.EmploymentTypes = append(out.EmploymentTypes, name)
	}

	for _, v := range d.WorkFormats {
		name, err := enumName(int32(v), pb.WorkFormat_name, "WORK_FORMAT_", false)
		if err != nil {
			return preferences.CareerPlan{}, err
		}

		out.WorkFormats = append(out.WorkFormats, name)
	}

	if c := d.Compensation; c != nil {
		min, err := amount(c.Minimum)
		if err != nil {
			return preferences.CareerPlan{}, err
		}

		max, err := amount(c.Maximum)
		if err != nil {
			return preferences.CareerPlan{}, err
		}

		period, err := enumName(int32(c.Period), pb.CompensationPeriod_name, "COMPENSATION_PERIOD_", true)
		if err != nil {
			return preferences.CareerPlan{}, err
		}

		out.Compensation = preferences.Compensation{
			Minimum:  min,
			Maximum:  max,
			Currency: c.GetCurrency(),
			Period:   period,
		}
	}

	return out, nil
}

func preferenceDetails(d preferences.CareerPlan) *pb.CareerPreferenceDetails {
	out := &pb.CareerPreferenceDetails{
		DesiredRoles:       append([]string(nil), d.DesiredRoles...),
		PreferredLocations: append([]string(nil), d.PreferredLocations...),
		WillingToRelocate:  value.Clone(d.WillingToRelocate),
	}
	for _, v := range d.SeniorityLevels {
		out.SeniorityLevels = append(out.SeniorityLevels, enumValue[pb.SeniorityLevel](v, "SENIORITY_LEVEL_", pb.SeniorityLevel_value))
	}

	for _, v := range d.EmploymentTypes {
		out.EmploymentTypes = append(out.EmploymentTypes, enumValue[pb.EmploymentType](v, "EMPLOYMENT_TYPE_", pb.EmploymentType_value))
	}

	for _, v := range d.WorkFormats {
		out.WorkFormats = append(out.WorkFormats, enumValue[pb.WorkFormat](v, "WORK_FORMAT_", pb.WorkFormat_value))
	}

	c := d.Compensation
	if c.Minimum != nil || c.Maximum != nil || c.Currency != "" || c.Period != "" {
		p := &pb.CompensationExpectation{
			Minimum: money(c.Minimum),
			Maximum: money(c.Maximum),
			Period:  enumValue[pb.CompensationPeriod](c.Period, "COMPENSATION_PERIOD_", pb.CompensationPeriod_value),
		}
		if c.Currency != "" {
			p.Currency = &c.Currency
		}

		out.Compensation = p
	}

	return out
}

func PreferencesValue(s preferences.Preferences) *pb.CareerPreferences {
	return &pb.CareerPreferences{
		CandidateId: s.CandidateID.String(),
		Details:     preferenceDetails(s.CareerPlan),
		Version:     s.Version,
		UpdatedAt:   stamp(s.UpdatedAt),
	}
}

func Preferences(p *preferences.Preferences) *pb.CareerPreferences {
	if p == nil {
		return nil
	}

	return PreferencesValue((*p))
}
