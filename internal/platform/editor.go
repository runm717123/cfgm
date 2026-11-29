package platform

func Editor(getenv func(string) string) string {
	for _, key := range []string{"VISUAL", "EDITOR"} {
		if value := getenv(key); value != "" {
			return value
		}
	}
	return fallbackEditor()
}
