package main

import (
	"yawps/pkg/engines/dart"
	"yawps/pkg/engines/flutter"
	"yawps/pkg/engines/golang"
	"yawps/pkg/engines/nodejs"
	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/composer"
	"yawps/pkg/tools/pkgman"
)

type workspace struct {
	reg        *rt.Registry
	php        *php.Engine
	goEng      *golang.Engine
	node       *nodejs.Engine
	dart       *dart.Engine
	flutter    *flutter.Engine
	composer   *composer.Tool
	pkgmanTool *pkgman.Tool
}

func buildWorkspace(paths *platform.Paths, env *platform.EnvManager, junctions platform.JunctionOps) *workspace {
	reg := rt.NewRegistry(paths, env, junctions)
	phpEng := php.NewEngine(paths, env, junctions)
	goEng := golang.NewEngine(paths, env, junctions)
	nodeEng := nodejs.NewEngine(paths, env, junctions)
	dartEng := dart.NewEngine(paths, env, junctions)
	flutterEng := flutter.NewEngine(paths, env, junctions)
	composerTool := composer.NewTool(reg)
	pkgmanTool := pkgman.NewTool(reg)

	reg.RegisterEngine(phpEng)
	reg.RegisterEngine(goEng)
	reg.RegisterEngine(nodeEng)
	reg.RegisterEngine(dartEng)
	reg.RegisterEngine(flutterEng)
	reg.RegisterTool(composerTool)
	reg.RegisterTool(pkgmanTool)

	return &workspace{
		reg:        reg,
		php:        phpEng,
		goEng:      goEng,
		node:       nodeEng,
		dart:       dartEng,
		flutter:    flutterEng,
		composer:   composerTool,
		pkgmanTool: pkgmanTool,
	}
}
