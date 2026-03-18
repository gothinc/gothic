module helloapp

go 1.25.1

require github.com/gothinc/gothic v0.0.0

require (
	github.com/garyburd/redigo v1.6.0 // indirect
	github.com/json-iterator/go v1.1.5 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.1 // indirect
	github.com/spf13/viper v1.3.1 // indirect
)

replace github.com/gothinc/gothic => ../..

replace github.com/spf13/viper => ../../third_party/viperlite
