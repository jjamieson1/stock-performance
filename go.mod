module github.com/jjamieson1/stock-performance

go 1.22.7

replace github.com/jjamieson1/celestial-sdk => /home/jjamieso/go/src/github.com/jjamieson1/celestial-sdk

require (
	github.com/bradfitz/gomemcache v0.0.0-20250403215159-8d39553ac7cf
	github.com/google/uuid v1.6.0
)

require github.com/jjamieson1/celestial-sdk v0.0.0-20240414132712-92d22832434e

require github.com/pkg/errors v0.9.1 // indirect

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/apex/log v1.9.0
	github.com/go-sql-driver/mysql v1.9.3 // indirect
	github.com/sirupsen/logrus v1.9.3 // indirect
	golang.org/x/sys v0.17.0 // indirect
)
