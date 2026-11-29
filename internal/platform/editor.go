package platform

type Preference struct{ Source, Executable string }

func Editor(getenv func(string) string) Preference {
	for _, key := range []string{"VISUAL", "EDITOR"} {
		if value := getenv(key); value != "" {
			return Preference{key, value}
		}
	}
	return Preference{"fallback", fallbackEditor()}
}
