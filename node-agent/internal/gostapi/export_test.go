package gostapi

// SetServicesURLForTest overrides the gost services GET URL (tests only).
func SetServicesURLForTest(u string) {
	setServicesURLForTest(u)
}
