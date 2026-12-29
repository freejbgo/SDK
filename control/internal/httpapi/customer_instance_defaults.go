package httpapi

type newInstanceDefaultsJSON struct {
	TrialDays          *int `json:"trialDays"`
	DeviceLimit        *int `json:"deviceLimit"`
	ConcurrencyLimit   *int `json:"concurrencyLimit"`
	BandwidthMbps      *int `json:"bandwidthMbps"`
}

func newInstanceDefaultsFromRow(trialDays, device, concurrency, bandwidth *int) newInstanceDefaultsJSON {
	return newInstanceDefaultsJSON{
		TrialDays:        trialDays,
		DeviceLimit:      device,
		ConcurrencyLimit: concurrency,
		BandwidthMbps:    bandwidth,
	}
}

func validateNewInstanceDefaults(d newInstanceDefaultsJSON) bool {
	if d.TrialDays == nil || d.DeviceLimit == nil || d.ConcurrencyLimit == nil || d.BandwidthMbps == nil {
		return false
	}
	return trialValueOK(*d.TrialDays) &&
		trialValueOK(*d.DeviceLimit) &&
		trialValueOK(*d.ConcurrencyLimit) &&
		trialValueOK(*d.BandwidthMbps)
}