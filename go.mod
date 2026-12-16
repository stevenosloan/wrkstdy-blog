module wrkstdy.com/site

go 1.27.2

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/disintegration/imaging v1.6.2
	github.com/evanw/esbuild v0.28.2
	github.com/fsnotify/fsnotify v1.10.1
	github.com/gen2brain/avif v0.6.0
	github.com/gen2brain/webp v0.6.4
	github.com/magefile/mage v1.17.2
	github.com/yuin/goldmark v1.8.6
	gopkg.in/yaml.v3 v3.0.1
	mvdan.cc/sh/v3 v3.15.0
)

require (
	github.com/ebitengine/purego v0.10.1 // indirect
	github.com/stevenosloan/plugh v0.1.0 // indirect
	github.com/tetratelabs/wazero v1.12.0 // indirect
	golang.org/x/image v0.47.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

tool (
	github.com/magefile/mage
	github.com/stevenosloan/plugh/cmd/plugh
)
