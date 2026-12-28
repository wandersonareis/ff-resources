package reader_test

import (
	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/reader"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/datastore"
	testcommon "ffresources/testdata/ffx"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReadManager(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "ReadManager Suite")
}

var _ = Describe("ReadManager", Ordered, func() {
	var (
		rootDir string
		env     *common.Env
	)

	BeforeAll(func() {
		Expect(testcommon.SetBuildBinPath()).To(Succeed())
		common.SetVerboseMode(false)
	})

	BeforeEach(func() {
		rootDir = testcommon.TreeFor("FFX")
		Expect(rootDir).NotTo(BeEmpty(), "árvore de fixtures do FFX deveria existir")
	})

	AfterEach(func() {
		ffxencoding.ClearAllCharMaps()
	})
	Context("when testing FFX (ffx)", func() {
		BeforeEach(func() {
			env = common.NewEnv(common.EnvConfig{
				Root:     rootDir,
				Platform: common.PlatformSteam,
				Version:  common.GameVersionFFX,
			})
		})

		Context("when all required files exist", func() {
			It("should initialize all character maps for available charsets", func() {
				Expect(reader.InitializeInternals(env, common.GameVersionFFX)).To(Succeed())

				// Verify that character maps were created for each charset
				for _, charset := range common.Charsets {
					byteToChar := ffxencoding.GetByteToCharMap(common.GameVersionFFX, charset)
					Expect(byteToChar).ToNot(BeNil(), "ByteToChar map should exist for charset %s", charset)
					Expect(byteToChar).ToNot(BeEmpty(), "ByteToChar map should be populated for charset %s", charset)

					charToByte := ffxencoding.GetCharToByteMap(common.GameVersionFFX, charset)
					Expect(charToByte).ToNot(BeNil(), "CharToByte map should exist for charset %s", charset)
					Expect(charToByte).ToNot(BeEmpty(), "CharToByte map should be populated for charset %s", charset)
				}
			})

			It("should prepare string macros for all localizations", func() {
				Expect(reader.InitializeInternals(env, common.GameVersionFFX)).To(Succeed())

				// Verify that macros were published into the datastore
				Expect(datastore.StoreFor(env).GetMacros(common.GameVersionFFX).Count()).To(BeNumerically(">", 0), "Datastore macros should be populated")
			})
			It("should handle Korean and Chinese localizations without output", func() {
				// This test verifies that kr and ch localizations are processed
				// but with printOutput set to false
				Expect(reader.InitializeInternals(env, common.GameVersionFFX)).To(Succeed())

				// We can't directly test the printOutput behavior in unit tests,
				// but we can verify the function completes without error
				Expect(datastore.StoreFor(env).GetMacros(common.GameVersionFFX)).ToNot(BeNil())
			})
		})
	})

	Context("when testing FFX-2 (ffx2)", func() {
		BeforeEach(func() {
			env = common.NewEnv(common.EnvConfig{
				Root:     testcommon.TreeFor("FFX-2"),
				Platform: common.PlatformSteam,
				Version:  common.GameVersionFFX2,
			})
		})

		Context("when all required files exist", func() {
			It("should initialize all character maps for available charsets", func() {
				// PrepareVersion recebe a versão explícita: o Env carrega a
				// versão do teste sem depender de config global.
				Expect(reader.PrepareVersion(env, common.GameVersionFFX2)).To(Succeed())

				// Verify that character maps were created for each charset
				for _, charset := range common.Charsets {
					byteToChar := ffxencoding.GetByteToCharMap(common.GameVersionFFX2, charset)
					Expect(byteToChar).ToNot(BeNil(), "ByteToChar map should exist for charset %s", charset)
					Expect(byteToChar).ToNot(BeEmpty(), "ByteToChar map should be populated for charset %s", charset)

					charToByte := ffxencoding.GetCharToByteMap(common.GameVersionFFX2, charset)
					Expect(charToByte).ToNot(BeNil(), "CharToByte map should exist for charset %s", charset)
					Expect(charToByte).ToNot(BeEmpty(), "CharToByte map should be populated for charset %s", charset)
				}
			})

			It("should prepare string macros for all localizations", func() {
				Expect(reader.PrepareVersion(env, common.GameVersionFFX2)).To(Succeed())

				Expect(datastore.StoreFor(env).GetMacros(common.GameVersionFFX2).Count()).To(BeNumerically(">", 0), "Datastore macros should be populated")
			})
			It("should handle Korean and Chinese localizations without output", func() {
				Expect(reader.PrepareVersion(env, common.GameVersionFFX2)).To(Succeed())

				Expect(datastore.StoreFor(env).GetMacros(common.GameVersionFFX2)).ToNot(BeNil())
			})
		})
	})

	Context("when game files are missing", func() {
		BeforeEach(func() {
			env = common.NewEnv(common.EnvConfig{
				Root:     "missing_resources",
				Platform: common.PlatformSteam,
				Version:  common.GameVersionFFX,
			})
		})

		It("inicializa sem erro: charsets são embutidos e macros ausentes são toleradas", func() {
			// Os charsets vivem em core/encoding/charset_tables.go - não há
			// mais I/O de tabela, então nada falha por recurso ausente aqui.
			// Macros ausentes são ignoradas silenciosamente (PrepareStringMacros).
			Expect(reader.InitializeInternals(env, common.GameVersionFFX)).To(Succeed())
		})
	})

	Context("when macro dictionary files are missing", func() {
		BeforeEach(func() {
			env = common.NewEnv(common.EnvConfig{
				Root:     rootDir + "/missing_macros",
				Platform: common.PlatformSteam,
				Version:  common.GameVersionFFX,
			})
		})

		It("should handle missing macro dictionary files gracefully", func() {
			Expect(func() {
				_ = reader.InitializeInternals(env, common.GameVersionFFX)
			}).ToNot(Panic())
		})
	})
})
