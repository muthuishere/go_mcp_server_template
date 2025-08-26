package utils

// Helper function to create string pointer
func ToStrPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func stringPtr(s string) *string {
	return &s
}

//func PtrToString(s *string) string {
//	return
//}

func truncateString(s string, maxLength int) string {
	if len(s) > maxLength {
		return s[:maxLength] + "..."
	}
	return s
}
