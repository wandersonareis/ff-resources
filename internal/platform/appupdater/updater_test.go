//go:build !server

package appupdater

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

func TestPrefixAssetMatcherPicksOwnApp(t *testing.T) {
	m := prefixAssetMatcher("pulse")
	assets := []github.ReleaseAsset{
		{Name: "spira-2.5.0-portable-windows-amd64.zip"},
		{Name: "pulse-2.5.0-portable-windows-amd64.zip"},
		{Name: "ff-resources-suite.zip"},
	}
	idx := m(updater.CheckRequest{Platform: "windows", Arch: "amd64"}, assets)
	if idx != 1 {
		t.Fatalf("índice = %d, quer 1 (pulse)", idx)
	}
}

func TestPrefixAssetMatcherIgnoresOtherAppAndPlatform(t *testing.T) {
	m := prefixAssetMatcher("pulse")
	assets := []github.ReleaseAsset{
		{Name: "spira-2.5.0-portable-windows-amd64.zip"},
		{Name: "pulse-2.5.0-portable-darwin-arm64.zip"},
		{Name: "ff-resources-suite.zip"},
	}
	if idx := m(updater.CheckRequest{Platform: "windows", Arch: "amd64"}, assets); idx != -1 {
		t.Fatalf("índice = %d, quer -1 (não há pulse windows/amd64)", idx)
	}
}

type fakeProvider struct {
	rel *updater.Release
	err error
}

func (f fakeProvider) Name() string { return "fake" }

func (f fakeProvider) Check(context.Context, updater.CheckRequest) (*updater.Release, error) {
	return f.rel, f.err
}

func (fakeProvider) Download(context.Context, *updater.Release, io.Writer, func(int64, int64)) error {
	return nil
}

func TestNoAssetIsUpToDate(t *testing.T) {
	p := noAssetIsUpToDate{inner: fakeProvider{
		err: errors.New("github: release v2.5.0 has no asset for windows/amd64"),
	}}
	rel, err := p.Check(context.Background(), updater.CheckRequest{})
	if err != nil {
		t.Fatalf("no asset deveria virar nil/nil: %v", err)
	}
	if rel != nil {
		t.Fatalf("release = %+v, quer nil", rel)
	}

	p = noAssetIsUpToDate{inner: fakeProvider{err: errors.New("network down")}}
	if _, err := p.Check(context.Background(), updater.CheckRequest{}); err == nil {
		t.Fatal("erro que não é de asset deveria propagar")
	}
}

func TestPrefixAssetMatcherLinuxPickPortableAndSkipPackages(t *testing.T) {
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")
	m := prefixAssetMatcher("spira")
	assets := []github.ReleaseAsset{
		{Name: "spira-2.5.0-linux-amd64.deb"},
		{Name: "spira-2.5.0-linux-amd64.rpm"},
		{Name: "spira-2.5.0-linux-amd64.AppImage"},
		{Name: "spira-2.5.0-portable-windows-amd64.zip"},
		{Name: "spira-2.5.0-portable-linux-amd64.zip"},
	}
	idx := m(updater.CheckRequest{Platform: "linux", Arch: "amd64"}, assets)
	if idx != 4 {
		t.Fatalf("índice = %d, quer 4 (portable-linux-amd64.zip)", idx)
	}
}

func TestPrefixAssetMatcherLinuxAppImagePicksAppImage(t *testing.T) {
	t.Setenv("APPIMAGE", "/home/user/spira.AppImage")
	t.Setenv("APPDIR", "/tmp/.mount_spira")
	m := prefixAssetMatcher("spira")
	assets := []github.ReleaseAsset{
		{Name: "spira-2.5.0-linux-amd64.deb"},
		{Name: "spira-2.5.0-linux-amd64.rpm"},
		{Name: "spira-2.5.0-portable-linux-amd64.zip"},
		{Name: "spira-2.5.0-linux-amd64.AppImage"},
		{Name: "pulse-2.5.0-linux-amd64.AppImage"},
	}
	idx := m(updater.CheckRequest{Platform: "linux", Arch: "amd64"}, assets)
	if idx != 3 {
		t.Fatalf("índice = %d, quer 3 (AppImage do spira)", idx)
	}
}

func TestPrefixAssetMatcherLinuxAppImageDoesNotPickPortable(t *testing.T) {
	t.Setenv("APPIMAGE", "/home/user/spira.AppImage")
	t.Setenv("APPDIR", "/tmp/.mount_spira")
	m := prefixAssetMatcher("spira")
	assets := []github.ReleaseAsset{
		{Name: "spira-2.5.0-portable-linux-amd64.zip"},
		{Name: "spira-2.5.0-linux-amd64.deb"},
	}
	if idx := m(updater.CheckRequest{Platform: "linux", Arch: "amd64"}, assets); idx != -1 {
		t.Fatalf("índice = %d, quer -1 (AppImage não pode trocar por zip/deb)", idx)
	}
}
