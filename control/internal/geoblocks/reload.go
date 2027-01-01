package geoblocks

// ReloadDir loads MaxMind CSV if present, otherwise sapics mirror CSV.
func ReloadDir(dir string) error {
	if err := Reload(dir); err == nil {
		mu.RLock()
		ok := len(byISO) > 0
		mu.RUnlock()
		if ok {
			return nil
		}
	}
	return ReloadSapics(dir)
}