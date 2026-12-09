package repo

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func BuildRuntimeBin(binOutDir string, rootPathPrefix string, env map[string]string, cover bool) (string, error) {
	const binToBuild = "remoteproc-runtime"
	repoRootDir, err := findRootDir()
	if err != nil {
		return "", err
	}
	binOut := filepath.Join(binOutDir, binToBuild)
	toBuild := filepath.Join(repoRootDir, "cmd", binToBuild)
	rootPathLDFlag := fmt.Sprintf("-X github.com/arm/remoteproc-runtime/internal/rootpath.prefix=%s", rootPathPrefix)

	args := []string{"build", "-ldflags", rootPathLDFlag, "-o", binOut}
	if cover {
		args = append(args, "-cover")
	}
	build := exec.Command("go", append(args, toBuild)...)
	build.Env = os.Environ()
	for k, v := range env {
		build.Env = append(build.Env, fmt.Sprintf("%s=%s", k, v))
	}

	if out, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("failed to build binary %s: %s\n%s", binOut, err, out)
	}
	return binOut, nil
}

const ShimBinName = "containerd-shim-remoteproc-v1"

func BuildShimBin(binOutDir string, env map[string]string, cover bool) (string, error) {
	repoRootDir, err := findRootDir()
	if err != nil {
		return "", err
	}
	binOut := filepath.Join(binOutDir, ShimBinName)
	args := []string{"build"}
	if cover {
		binOut += "-instrumented"
		args = append(args, "-cover")
	}
	toBuild := filepath.Join(repoRootDir, "cmd", ShimBinName)
	build := exec.Command("go", append(args, "-o", binOut, toBuild)...)
	build.Env = os.Environ()
	for k, v := range env {
		build.Env = append(build.Env, fmt.Sprintf("%s=%s", k, v))
	}

	if out, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("failed to build binary %s: %s\n%s", binOut, err, out)
	}
	return binOut, nil
}
