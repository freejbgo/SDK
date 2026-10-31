package gostapi

// SetServicesURLForTest overrides the gost services GET URL (tests only).
func SetServicesURLForTest(u string) {
	setServicesURLForTest(u)
}

// SetAPIBaseURLForTest overrides the gost API base URL (tests only).
func SetAPIBaseURLForTest(u string) {
	setAPIBaseURLForTest(u)
}
