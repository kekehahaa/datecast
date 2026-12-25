
package qrcodee

import (
	"fmt"

	"github.com/skip2/go-qrcode"
)

func GenearateQrCode(url string, size int) ([]byte, error) {
	const op = "qrcode.GenerateQrCode"

	qrCode, err := qrcode.Encode(url, qrcode.Medium, size)
	if err != nil {
		return nil, fmt.Errorf("%s, %w", op, err)
	}

	return qrCode, nil
}
