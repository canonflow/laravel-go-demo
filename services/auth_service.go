package services

import (
	"context"
	"errors"
	"time"

	"app/internal/shared"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid or expired token")
	ErrMissingClaim = errors.New("required claim missing or malformed")
	ErrTokenExpired = errors.New("token has expired")
	ErrInvalidClaim = errors.New("invalid claim type")
)

type authOption struct {
	sameSite string
	path     string
	domain   string
	secure   bool
	httpOnly bool
}

type authService struct {
	key    string
	option authOption
}

func newAuthService(
	key, sameSite, path, domain string,
	secure, httpOnly bool,
) *authService {
	return &authService{
		key: key,
		option: authOption{
			sameSite: sameSite,
			path:     path,
			domain:   domain,
			secure:   secure,
			httpOnly: httpOnly,
		},
	}
}

func (s *authService) CreateAccessToken(id int64, email string, durationInMinutes uint) (string, error) {
	now := time.Now() // UTC
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":        id,
		"email":      email,
		"iat":        jwt.NewNumericDate(now),
		"expired_at": jwt.NewNumericDate(now.Add(time.Minute * time.Duration(durationInMinutes))),
	})
	tokenString, err := token.SignedString([]byte(s.key))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (s *authService) ParseToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(s.key), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	// Check expired_at BEFORE trusting/extracting anything else from claims
	if err := checkExpiration(claims); err != nil {
		return nil, err
	}

	return claims, err
}

func (s *authService) GetUserID(payload any) (int64, error) {
	switch payload.(type) {
	case jwt.MapClaims:
		p := payload.(jwt.MapClaims)
		userId, err := getValueFromJwt[int64](p, "sub")
		if err != nil {
			return 0, ErrMissingClaim
		}

		return userId, nil
	case string:
		tokenString := payload.(string)
		p, err := s.ParseToken(tokenString)
		if err != nil {
			return 0, err
		}
		userId, err := getValueFromJwt[int](p, "sub")
		if err != nil {
			return 0, ErrMissingClaim
		}

		return int64(userId), nil
	default:
		return 0, nil
	}
}

func (s *authService) GetEmail(payload any) (string, error) {
	switch payload.(type) {
	case jwt.MapClaims:
		p := payload.(jwt.MapClaims)
		email, err := getValueFromJwt[string](p, "email")
		if err != nil {
			return "", ErrMissingClaim
		}

		return email, nil
	case string:
		tokenString := payload.(string)
		p, err := s.ParseToken(tokenString)
		if err != nil {
			return "", err
		}
		email, err := getValueFromJwt[string](p, "email")
		if err != nil {
			return "", ErrMissingClaim
		}

		return email, nil
	default:
		return "", nil
	}
}

func (s *authService) GetUserIDFromContext(ctx context.Context) (int64, bool) {
	userId, ok := ctx.Value(shared.JwtUserIDKey{}).(int64)
	if !ok {
		return 0, false
	}

	return userId, true
}

func (s *authService) GetEmailFromContext(ctx context.Context) (string, bool) {
	userId, ok := ctx.Value(shared.JwtEmailKey{}).(string)
	if !ok {
		return "", false
	}

	return userId, true
}

func getValueFromJwt[T any](claims jwt.MapClaims, attribute string) (T, error) {
	var zero T

	raw, ok := claims[attribute]

	if !ok {
		return zero, ErrMissingClaim
	}

	// Direct match (string, bool, float64, map[string]any, ...)
	if value, ok := raw.(T); ok {
		return value, nil
	}

	// JSON numbers are float64; convert to the requested numeric type
	if f, ok := raw.(float64); ok {
		switch any(zero).(type) {
		case int:
			return any(int(f)).(T), nil
		case int64:
			return any(int64(f)).(T), nil
		case int32:
			return any(int32(f)).(T), nil
		case uint:
			return any(uint(f)).(T), nil
		}
	}

	return zero, ErrInvalidClaim
}

// checkExpiration validates the custom "expired_at" claim manually,
// since it's not the standard "exp" claim jwt/v5 auto-validates.
func checkExpiration(claims jwt.MapClaims) error {
	expiredAtFloat, err := getValueFromJwt[float64](claims, "expired_at")
	if err != nil {
		return err
	}

	expiredAt := time.Unix(int64(expiredAtFloat), 0)

	if time.Now().After(expiredAt) {
		return ErrTokenExpired
	}

	return nil
}
