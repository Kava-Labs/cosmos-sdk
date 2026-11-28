test-integration:
	go test ./integration/... -timeout 30m

test-integration-cov:
	go test ./integration/... -timeout 30m -coverpkg=../... -coverprofile=integration-profile.out -covermode=atomic

# Each E2E package starts a validator network and allocates local ports.
test-e2e:
	go test -p 1 ./e2e/... -mod=readonly -timeout 30m -race -tags='e2e'

test-e2e-cov:
	go test -p 1 ./e2e/... -mod=readonly -timeout 30m -race -tags='e2e' -coverpkg=../... -coverprofile=e2e-profile.out -covermode=atomic
