module github.com/jjamieson1/stock-performance

go 1.22.7

replace github.com/jjamieson1/celestial-sdk => /home/jjamieso/go/src/github.com/jjamieson1/celestial-sdk

require (
	github.com/bradfitz/gomemcache v0.0.0-20250403215159-8d39553ac7cf
	github.com/google/uuid v1.6.0
)

require github.com/jjamieson1/celestial-sdk v0.0.0-20240414132712-92d22832434e // indirect
