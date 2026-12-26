package goimpl

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
)

func TestWarnEnvironmentImport(t *testing.T) {
	dir := t.TempDir()
	write := func(content string, path ...string) string {
		file := filepath.Join(append([]string{dir}, path...)...)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0600))
		return file
	}
	prod := write(`{ replicas: 3 }`, "environments", "prod", "main.jsonnet")
	dev := write(`(import "../prod/main.jsonnet") + { replicas: 1 }`, "environments", "dev", "main.jsonnet")
	lib := write(`import "../environments/prod/main.jsonnet"`, "lib", "prod.libsonnet")
	usesLib := write(`import "prod.libsonnet"`, "environments", "uses-lib", "main.jsonnet")

	evaluate := func(file string) string {
		var out bytes.Buffer
		previous := log.Logger
		log.Logger = zerolog.New(&out)
		defer func() { log.Logger = previous }()

		_, err := MakeRawVM([]string{filepath.Join(dir, "lib")}, nil, nil, 0).EvaluateFile(file)
		require.NoError(t, err)
		return out.String()
	}

	require.Empty(t, evaluate(prod))

	fromEnvironment := evaluate(dev)
	require.Contains(t, fromEnvironment, "Environments should not be imported")
	require.Contains(t, fromEnvironment, filepath.ToSlash(filepath.Join("environments", "dev", "main.jsonnet")))
	require.Empty(t, evaluate(dev), "the same import is only reported once")

	require.Contains(t, evaluate(usesLib), filepath.Base(lib))

	// This is how Tanka evaluates an environment together with other code
	var out bytes.Buffer
	previous := log.Logger
	log.Logger = zerolog.New(&out)
	defer func() { log.Logger = previous }()
	for _, path := range []string{prod, filepath.Dir(prod)} {
		_, err := MakeRawVM(nil, nil, nil, 0).EvaluateAnonymousSnippet(path, `import "`+filepath.ToSlash(prod)+`"`)
		require.NoError(t, err)
	}
	require.Empty(t, out.String())
}
