module github.com/gocrm/services/auth

go 1.24

require (
	github.com/gin-gonic/gin v1.10.0
	github.com/go-playground/validator/v10 v10.22.0
	github.com/gocrm/pkg v0.0.0-00010101000000-000000000000
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.6.0
	golang.org/x/crypto v0.25.0
	google.golang.org/grpc v1.65.0
	google.golang.org/protobuf v1.34.2
)

// Local resolution of the shared module. The Go workspace (go.work) handles
// this during multi-module builds; the replace keeps single-module commands
// (go mod tidy, Docker builds without the workspace) working too.
replace github.com/gocrm/pkg => ../pkg
