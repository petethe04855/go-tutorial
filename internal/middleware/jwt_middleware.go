package middleware

import (
	"go-tutorial/internal/model"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// ฟังก์ชันนี้จะรับ Secret Key มาและคืนค่าเป็น Fiber Handler (Middleware)
func RequireJWT(secretKey string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. ดึงค่าจาก Header ที่ชื่อว่า "Authorization"
		authHeader := c.Get("Authorization")

		// 2. เช็กว่าส่งมาไหม และมีคำว่า "Bearer " นำหน้าหรือเปล่า
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(model.ErrorResponse{
				Success:   false,
				ErrorCode: "MISSING_TOKEN",
				Message:   "กรุณาส่งบัตรผ่านทาง (Token) มาด้วย",
			})
		}

		// 3. ตัดคำว่า "Bearer " ออก เพื่อเอาแต่ก้อน Token เพียวๆ
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 4. ตรวจสอบ Token ด้วย Secret Key ที่เรากำหนด
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// ตรวจสอบวิธีการเข้ารหัสว่าเป็นแบบ HMAC หรือไม่ (ความปลอดภัยเพิ่มเติม)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return []byte(secretKey), nil
		})

		// 5. ถ้าเกิด Error ในการอ่าน หรือ Token หมดอายุ/ปลอมแปลง
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(model.ErrorResponse{
				Success:   false,
				ErrorCode: "INVALID_TOKEN",
				Message:   "Token ของคุณไม่ถูกต้องหรือหมดอายุแล้ว",
			})
		}

		// 6. ถ้าผ่านทุกด่าน! สั่งให้ไปด่านต่อไป (Handler) ได้เลย
		return c.Next()
	}
}
