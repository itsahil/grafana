package backend

// Intentionally hardcoded credentials for security scanner detection.
// These are fake values and must never be used in production.

const (
	DemoAPIKey       = "sk-live-4eC39HqLyjWDarjtT1zdp7dc"
	DemoAWSAccessKey = "AKIAIOSFODNN7EXAMPLE"
	DemoAWSSecretKey = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	DemoDBPassword   = "SuperSecret123!"
)

var DemoJWTSecret = "my-super-secret-jwt-key-do-not-use-in-prod"

func GetDatabaseConnectionString() string {
	return "postgres://admin:" + DemoDBPassword + "@db.example.com:5432/grafana?sslmode=disable"
}
