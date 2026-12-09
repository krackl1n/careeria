package converter

import (
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

func preferencesInput(d *pb.CareerPreferenceDetailsInput) (preferences.CareerPlan, error) {
	if d == nil {
		return preferences.CareerPlan{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	out := preferences.CareerPlan{
		DesiredRoles:       append([]string(nil), d.DesiredRoles...),
		PreferredLocations: append([]string(nil), d.PreferredLocations...),
		Relocation:         relocation(d.WillingToRelocate),
	}
	for _, v := range d.SeniorityLevels {
		name, err := enumName(int32(v), pb.SeniorityLevel_name, "SENIORITY_LEVEL_", false)
		if err != nil {
			return preferences.CareerPlan{}, apperr.Wrap("converter.preferencesInput", err)
		}

		out.SeniorityLevels = append(out.SeniorityLevels, preferences.SeniorityLevel(name))
	}

	for _, v := range d.EmploymentTypes {
		name, err := enumName(int32(v), pb.EmploymentType_name, "EMPLOYMENT_TYPE_", false)
		if err != nil {
			return preferences.CareerPlan{}, apperr.Wrap("converter.preferencesInput", err)
		}

		out.EmploymentTypes = append(out.EmploymentTypes, preferences.EmploymentType(name))
	}

	for _, v := range d.WorkFormats {
		name, err := enumName(int32(v), pb.WorkFormat_name, "WORK_FORMAT_", false)
		if err != nil {
			return preferences.CareerPlan{}, apperr.Wrap("converter.preferencesInput", err)
		}

		out.WorkFormats = append(out.WorkFormats, preferences.WorkFormat(name))
	}

	if c := d.Compensation; c != nil {
		min, err := amount(c.Minimum)
		if err != nil {
			return preferences.CareerPlan{}, apperr.Wrap("converter.preferencesInput", err)
		}

		max, err := amount(c.Maximum)
		if err != nil {
			return preferences.CareerPlan{}, apperr.Wrap("converter.preferencesInput", err)
		}

		period, err := enumName(int32(c.Period), pb.CompensationPeriod_name, "COMPENSATION_PERIOD_", true)
		if err != nil {
			return preferences.CareerPlan{}, apperr.Wrap("converter.preferencesInput", err)
		}

		out.Compensation = preferences.Compensation{
			Minimum:  min,
			Maximum:  max,
			Currency: c.GetCurrency(),
			Period:   preferences.SalaryPeriod(period),
		}
	}

	return out, nil
}

func preferenceDetails(d preferences.CareerPlan) *pb.CareerPreferenceDetails {
	out := &pb.CareerPreferenceDetails{
		DesiredRoles:       append([]string(nil), d.DesiredRoles...),
		PreferredLocations: append([]string(nil), d.PreferredLocations...),
		WillingToRelocate:  relocationValue(d.Relocation),
	}
	for _, v := range d.SeniorityLevels {
		out.SeniorityLevels = append(out.SeniorityLevels, enumValue[pb.SeniorityLevel](string(v), "SENIORITY_LEVEL_", pb.SeniorityLevel_value))
	}

	for _, v := range d.EmploymentTypes {
		out.EmploymentTypes = append(out.EmploymentTypes, enumValue[pb.EmploymentType](string(v), "EMPLOYMENT_TYPE_", pb.EmploymentType_value))
	}

	for _, v := range d.WorkFormats {
		out.WorkFormats = append(out.WorkFormats, enumValue[pb.WorkFormat](string(v), "WORK_FORMAT_", pb.WorkFormat_value))
	}

	c := d.Compensation
	if c.Minimum.Specified || c.Maximum.Specified || c.Currency != "" || c.Period != "" {
		p := &pb.CompensationExpectation{
			Minimum: money(c.Minimum),
			Maximum: money(c.Maximum),
			Period:  enumValue[pb.CompensationPeriod](string(c.Period), "COMPENSATION_PERIOD_", pb.CompensationPeriod_value),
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

func relocation(v *bool) preferences.Relocation {
	if v == nil {
		return preferences.RelocationUnspecified
	}
	if *v {
		return preferences.RelocationAllowed
	}
	return preferences.RelocationNotAllowed
}

func relocationValue(v preferences.Relocation) *bool {
	if v == preferences.RelocationUnspecified {
		return nil
	}
	willing := v == preferences.RelocationAllowed
	return &willing
}
