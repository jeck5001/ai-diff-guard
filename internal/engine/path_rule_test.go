package engine

import (
	"testing"
)

func TestGlobMatch(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		// ** patterns
		{"**/auth/**", "src/main/java/com/app/auth/UserService.java", true},
		{"**/auth/**", "auth/login.go", true},
		{"**/auth/**", "src/auth/test.go", true},
		{"**/auth/**", "src/main/readme.md", false},

		// ** at end
		{".github/workflows/**", ".github/workflows/ci.yml", true},
		{".github/workflows/**", ".github/workflows/deploy/prod.yml", true},
		{".github/workflows/**", ".github/readme.md", false},

		// ** at start
		{"**/crypto/**", "pkg/crypto/aes.go", true},
		{"**/db/**", "internal/db/conn.go", true},

		// exact match
		{"Dockerfile", "Dockerfile", true},
		{"Dockerfile", "src/Dockerfile", false},
		{"Jenkinsfile", "Jenkinsfile", true},

		// wildcard
		{"docker-compose*.yml", "docker-compose.yml", true},
		{"docker-compose*.yml", "docker-compose-dev.yml", true},
		{"build.gradle*", "build.gradle", true},
		{"build.gradle*", "build.gradle.kts", true},
		{"requirements*.txt", "requirements.txt", true},
		{"requirements*.txt", "requirements-dev.txt", true},

		// prefix with **
		{"k8s/**", "k8s/deployment.yaml", true},
		{"k8s/**", "k8s/prod/ingress.yaml", true},
		{"k8s/**", "src/k8s/test.yaml", false},

		// no match
		{"**/helm/**", "src/main/app.go", false},
		{"**/security/**", "src/utils/helper.go", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.path, func(t *testing.T) {
			got := globMatch(tt.pattern, tt.path)
			if got != tt.want {
				t.Errorf("globMatch(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
			}
		})
	}
}
