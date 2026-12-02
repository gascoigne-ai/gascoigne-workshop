module github.com/gascoigne-ai/gascoigne-workshop

go 1.27.4

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/bufbuild/protocompile v0.14.1
	github.com/gascoigne-ai/uitoolkit v0.0.1
	github.com/gascoigne-ai/uitoolkit/backend/ebiten v0.0.1
	github.com/hajimehoshi/ebiten/v2 v2.10.5
	golang.org/x/image v0.45.0
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/purego v0.11.0 // indirect
	github.com/gascoigne-ai/uitoolkit/backend/wgpu v0.0.1
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef // indirect
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
)

replace github.com/gascoigne-ai/uitoolkit/backend/wgpu => ../../uitoolkit/main/backend/wgpu
