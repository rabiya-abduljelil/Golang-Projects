package delivery

func FeeForArea(area string, subtotalSantim int) int {
	// Free delivery when the subtotal is at least 500 birr.
	if subtotalSantim >= 50000 {
		return 0
	}

	switch area {
	case "Bole":
		return 3000
	case "Kazanchis":
		return 3500
	case "Piassa":
		return 4000
	case "Megenagna":
		return 4500
	default:
		return 5000
	}
}
