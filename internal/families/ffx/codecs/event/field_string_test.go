package event_test

import (
	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFieldString(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "FieldString Suite")
}

var _ = Describe("FieldString", func() {
	var (
		testBytes []byte
		charset   string
	)

	BeforeEach(func() {
		// Setup test data
		charset = "us"
		setupFieldStringCharMaps()

		// Create test byte data that mimics the field string format
		// Header format: count (2 bytes) + headers (8 bytes each) + string data
		testBytes = []byte{
			// Count: 2 strings (16 bytes total for headers)
			0x10, 0x00, // count = 16 (0x0010) -> 16/8 = 2 strings
			0x00, 0x00, // padding

			// First string header (8 bytes)
			0x14, 0x00, 0x00, 0x00, // regular: offset=20 (0x14), flags=0, choices=0
			0x18, 0x00, 0x01, 0x02, // simplified: offset=24 (0x18), flags=1, choices=2

			// Second string header (8 bytes)
			0x1C, 0x00, 0x00, 0x00, // regular: offset=28 (0x1C), flags=0, choices=0
			0x1C, 0x00, 0x00, 0x00, // simplified: offset=28 (same as regular)

			// String data starting at offset 16 (0x10)
			0x50, 0x51, 0x52, 0x00, // "ABC" + null terminator at offset 20 (0x14)
			0x53, 0x54, 0x00, // "DE" + null terminator at offset 24 (0x18)
			0x50, 0x51, 0x52, 0x00, // "ABC" + null terminator at offset 20 (0x14)
			0x00, // null terminator at offset 28 (0x1C) - empty string
		}
	})

	Describe("NewFieldString", func() {
		Context("when creating a new FieldString", func() {
			It("should correctly parse header data", func() {
				fs := event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x0014, 0x01, 0x02, 0x0018, 0x02, 0x03, testBytes, common.GameVersionFFX)

				Expect(fs.Charset).To(Equal(charset))
				Expect(fs.RegularOffset).To(Equal(20))
				Expect(fs.RegularFlags).To(Equal(1))
				Expect(fs.RegularChoices).To(Equal(2))
				Expect(fs.SimplifiedOffset).To(Equal(24))
				Expect(fs.SimplifiedFlags).To(Equal(2))
				Expect(fs.SimplifiedChoices).To(Equal(3))
			})

			It("should extract correct byte sequences", func() {
				fs := event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x0014, 0x00, 0x00, 0x0018, 0x00, 0x00, testBytes, common.GameVersionFFX)

				// Should extract "ABC" and "DE"
				Expect(fs.RegularBytes).To(Equal([]byte{0x50, 0x51, 0x52}))
				Expect(fs.SimplifiedBytes).To(Equal([]byte{0x53, 0x54}))
			})

			It("should handle same offset for regular and simplified", func() {
				fs := event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x0014, 0x00, 0x00, 0x0014, 0x00, 0x00, testBytes, common.GameVersionFFX)

				// Both should point to same byte sequence
				Expect(fs.RegularBytes).To(Equal(fs.SimplifiedBytes))
			})
		})
	})

	Describe("FromFieldStringData", func() {
		Context("when parsing field string data", func() {
			It("should correctly parse multiple field strings", func() {
				strings, err := event.FromFieldStringData(eventTestEnv(common.GameVersionFFX), testBytes, charset, common.GameVersionFFX)

				Expect(err).ToNot(HaveOccurred())
				Expect(strings).To(HaveLen(2))

				// First string
				Expect(strings[0].RegularOffset).To(Equal(16))
				Expect(strings[0].SimplifiedOffset).To(Equal(20))

				// Second string
				Expect(strings[1].RegularOffset).To(Equal(24))
				Expect(strings[1].RegularFlags).To(Equal(1))
				Expect(strings[1].RegularChoices).To(Equal(2))
				Expect(strings[1].SimplifiedOffset).To(Equal(28))
			})

			It("should handle empty byte arrays", func() {
				strings, err := event.FromFieldStringData(eventTestEnv(common.GameVersionFFX), []byte{}, charset, common.GameVersionFFX)

				Expect(err).ToNot(HaveOccurred())
				Expect(strings).To(BeEmpty())
			})

			It("should support print option", func() {
				// This mainly tests that print doesn't cause errors
				strings, err := event.FromFieldStringData(eventTestEnv(common.GameVersionFFX), testBytes, charset, common.GameVersionFFX)

				Expect(err).ToNot(HaveOccurred())
				Expect(strings).To(HaveLen(2))
			})
		})
	})

	Describe("Header conversion methods", func() {
		var fs *event.FieldString

		BeforeEach(func() {
			fs = &event.FieldString{
				RegularOffset:     0x1234,
				RegularFlags:      0x56,
				RegularChoices:    0x78,
				SimplifiedOffset:  0x9ABC,
				SimplifiedFlags:   0xDE,
				SimplifiedChoices: 0xF0,
			}
		})

		It("should convert regular header to bytes correctly", func() {
			result := fs.ToRegularHeaderBytes()
			expected := []byte{0x34, 0x12, 0x56, 0x78} // little-endian representation of 0x34125678
			Expect(result).To(Equal(expected))
		})

		It("should convert simplified header to bytes correctly", func() {
			result := fs.ToSimplifiedHeaderBytes()
			expected := []byte{0xbc, 0x9a, 0xde, 0xf0} // little-endian representation of 0xBC9ADEF0
			Expect(result).To(Equal(expected))
		})
	})

	Describe("String methods", func() {
		var fs *event.FieldString

		BeforeEach(func() {
			fs = event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x0014, 0x00, 0x00, 0x0018, 0x00, 0x00, testBytes, common.GameVersionFFX)
		})

		It("should return regular string", func() {
			result := fs.GetRegularString()
			Expect(result).To(Equal("ABC"))
		})

		It("should return simplified string", func() {
			result := fs.GetSimplifiedString()
			Expect(result).To(Equal("DE"))
		})

		It("should detect distinct simplified strings", func() {
			Expect(fs.HasDistinctSimplified()).To(BeTrue())
		})

		It("should detect same simplified strings", func() {
			sameFs := event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x0014, 0x00, 0x00, 0x0014, 0x00, 0x00, testBytes, common.GameVersionFFX)
			Expect(sameFs.HasDistinctSimplified()).To(BeFalse())
		})

		It("should format string representation correctly", func() {
			result := fs.String()
			Expect(result).To(Equal("ABC (Simplified: DE)"))
		})

		It("should format string representation without simplified when same", func() {
			sameFs := event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x0014, 0x00, 0x00, 0x0014, 0x00, 0x00, testBytes, common.GameVersionFFX)
			result := sameFs.String()
			Expect(result).To(Equal("ABC"))
		})

		It("should detect empty strings", func() {
			emptyFs := event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x001E, 0x00, 0x00, 0x001E, 0x00, 0x00, testBytes, common.GameVersionFFX)
			Expect(emptyFs.IsEmpty()).To(BeTrue())
		})
	})

	Describe("String modification methods", func() {
		var fs *event.FieldString

		BeforeEach(func() {
			fs = event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x0014, 0x00, 0x00, 0x0018, 0x00, 0x00, testBytes, common.GameVersionFFX)
		})

		It("should set regular string", func() {
			fs.SetRegularString("NEW")
			Expect(fs.GetRegularString()).To(Equal("NEW"))
		})

		It("should set simplified string", func() {
			fs.SetSimplifiedString("SIMPLE")
			Expect(fs.GetSimplifiedString()).To(Equal("SIMPLE"))
		})

		It("should sync simplified when setting regular on synced strings", func() {
			// Create a synced field string
			syncedFs := event.NewFieldString(eventTestEnv(common.GameVersionFFX), charset, 0x0014, 0x00, 0x00, 0x0014, 0x00, 0x00, testBytes, common.GameVersionFFX)
			Expect(syncedFs.HasDistinctSimplified()).To(BeFalse())

			syncedFs.SetRegularString("SYNCED")
			Expect(syncedFs.GetRegularString()).To(Equal("SYNCED"))
			Expect(syncedFs.GetSimplifiedString()).To(Equal("SYNCED"))
		})

		It("should update charset", func() {
			fs.SetCharset("jp")
			Expect(fs.Charset).To(Equal("jp"))
		})

		It("should not update charset when same", func() {
			originalCharset := fs.Charset
			fs.SetCharset(originalCharset)
			Expect(fs.Charset).To(Equal(originalCharset))
		})

		It("should not update charset when empty", func() {
			originalCharset := fs.Charset
			fs.SetCharset("")
			Expect(fs.Charset).To(Equal(originalCharset))
		})
	})

	Describe("RebuildFieldStrings", func() {
		Context("when rebuilding field strings", func() {
			var fieldStrings []*event.FieldString

			BeforeEach(func() {
				// Create test field strings
				fs1 := &event.FieldString{
					Charset: charset,
					Version: common.GameVersionFFX,
				}
				fs1.SetRegularString("Hello")
				fs1.SetSimplifiedString("Hi")

				fs2 := &event.FieldString{
					Charset: charset,
					Version: common.GameVersionFFX,
				}
				fs2.SetRegularString("World")
				fs2.SetSimplifiedString("World") // Same as regular

				fieldStrings = []*event.FieldString{fs1, fs2}
			})

			It("should rebuild strings into byte format", func() {
				result := event.RebuildFieldStrings(fieldStrings, charset, common.GameVersionFFX)

				// Should contain the string bytes
				Expect(result).ToNot(BeEmpty())
				// The exact content depends on StringToBytes implementation
			})

			It("should handle empty field strings list", func() {
				result := event.RebuildFieldStrings([]*event.FieldString{}, charset, common.GameVersionFFX)
				Expect(result).To(BeEmpty())
			})
		})
	})

	Describe("LocalizedFieldStringObject", func() {
		var (
			localizedObj *event.LocalizedFieldStringObject
			testFS1      *event.FieldString
			testFS2      *event.FieldString
		)

		BeforeEach(func() {
			setupFieldStringCharMaps()
			localizedObj = event.NewLocalizedFieldStringObject()

			// Create test field strings
			testFS1 = &event.FieldString{
				Charset:      "us",
				Version:      common.GameVersionFFX,
				RegularBytes: []byte{0x50, 0x51, 0x52}, // "ABC"
			}
			testFS2 = &event.FieldString{
				Charset:      "us",
				Version:      common.GameVersionFFX,
				RegularBytes: []byte{0x53, 0x54, 0x55}, // "DEF"
			}
		})

		Describe("NewLocalizedFieldStringObject", func() {
			It("should create an empty object", func() {
				obj := event.NewLocalizedFieldStringObject()
				Expect(obj).ToNot(BeNil())
				Expect(obj.Contents).ToNot(BeNil())
				Expect(len(obj.Contents)).To(Equal(0))
			})

			It("should create an object with initial content", func() {
				obj := event.NewLocalizedFieldStringObjectWithContent("us", testFS1)
				Expect(obj).ToNot(BeNil())
				Expect(len(obj.Contents)).To(Equal(1))
				Expect(obj.GetLocalizedContent("us")).To(Equal(testFS1))
			})
		})

		Describe("SetLocalizedContent", func() {
			Context("when setting new content", func() {
				It("should add content for a localization", func() {
					localizedObj.SetLocalizedContent("us", testFS1)
					Expect(localizedObj.GetLocalizedContent("us")).To(Equal(testFS1))
				})

				It("should update existing content", func() {
					localizedObj.SetLocalizedContent("us", testFS1)
					localizedObj.SetLocalizedContent("us", testFS2)
					Expect(localizedObj.GetLocalizedContent("us")).To(Equal(testFS2))
				})
			})

			Context("when setting empty content", func() {
				BeforeEach(func() {
					localizedObj.SetLocalizedContent("us", testFS1)
				})

				It("should not overwrite existing content with empty content", func() {
					emptyFS := &event.FieldString{
						Charset:      "us",
						Version:      common.GameVersionFFX,
						RegularBytes: []byte{},
					}
					localizedObj.SetLocalizedContent("us", emptyFS)
					Expect(localizedObj.GetLocalizedContent("us")).To(Equal(testFS1))
				})
			})
		})

		Describe("ReadAndSetLocalizedContent", func() {
			It("should create and set content from byte data", func() {
				testBytes := []byte{
					0x41, 0x42, 0x43, 0x00, // "ABC" + null
				}

				localizedObj.ReadAndSetLocalizedContent(eventTestEnv(common.GameVersionFFX), "us", testBytes, 0x0000, 0x00, 0x00, 0x0000, 0x00, 0x00, common.GameVersionFFX)

				content := localizedObj.GetLocalizedContent("us")
				Expect(content).ToNot(BeNil())
				Expect(content.Charset).To(Equal("us"))
			})

			It("should handle nil bytes gracefully", func() {
				localizedObj.ReadAndSetLocalizedContent(eventTestEnv(common.GameVersionFFX), "us", nil, 0x0000, 0x00, 0x00, 0x0000, 0x00, 0x00, common.GameVersionFFX)
				Expect(localizedObj.GetLocalizedContent("us")).To(BeNil())
			})
		})

		Describe("GetLocalizedContent and GetLocalizedString", func() {
			BeforeEach(func() {
				localizedObj.SetLocalizedContent("us", testFS1)
				localizedObj.SetLocalizedContent("jp", testFS2)
			})

			It("should return the correct content for a localization", func() {
				Expect(localizedObj.GetLocalizedContent("us")).To(Equal(testFS1))
				Expect(localizedObj.GetLocalizedContent("jp")).To(Equal(testFS2))
			})

			It("should return nil for non-existent localization", func() {
				Expect(localizedObj.GetLocalizedContent("fr")).To(BeNil())
			})

			It("should return the string representation", func() {
				usString := localizedObj.GetLocalizedString("us")
				jpString := localizedObj.GetLocalizedString("jp")

				Expect(usString).ToNot(BeEmpty())
				Expect(jpString).ToNot(BeEmpty())
			})

			It("should return empty string for non-existent localization", func() {
				Expect(localizedObj.GetLocalizedString("fr")).To(Equal(""))
			})
		})

		Describe("GetDefaultContent", func() {
			It("should return US localization as default", func() {
				localizedObj.SetLocalizedContent("us", testFS1)
				localizedObj.SetLocalizedContent("jp", testFS2)

				defaultContent := localizedObj.GetDefaultContent()
				Expect(defaultContent).To(Equal(testFS1))
			})

			It("should return nil if no US content exists", func() {
				localizedObj.SetLocalizedContent("jp", testFS2)
				defaultContent := localizedObj.GetDefaultContent()
				Expect(defaultContent).To(BeNil())
			})
		})

		Describe("CopyInto", func() {
			It("should copy all content to another object", func() {
				localizedObj.SetLocalizedContent("us", testFS1)
				localizedObj.SetLocalizedContent("jp", testFS2)

				otherObj := event.NewLocalizedFieldStringObject()
				localizedObj.CopyInto(otherObj)

				Expect(otherObj.GetLocalizedContent("us")).To(Equal(testFS1))
				Expect(otherObj.GetLocalizedContent("jp")).To(Equal(testFS2))
			})
		})

		Describe("WriteAllContent", func() {
			It("should format all content with localization labels", func() {
				localizedObj.SetLocalizedContent("us", testFS1)
				localizedObj.SetLocalizedContent("jp", testFS2)

				result := localizedObj.WriteAllContent()
				Expect(result).To(ContainSubstring("["))
				Expect(result).To(ContainSubstring("]"))
			})
		})

		Describe("String", func() {
			It("should return default content string representation", func() {
				localizedObj.SetLocalizedContent("us", testFS1)
				result := localizedObj.String()
				Expect(result).ToNot(BeEmpty())
			})

			It("should return empty string when no default content", func() {
				result := localizedObj.String()
				Expect(result).To(Equal(""))
			})
		})
	})
})

// Helper function to setup basic character maps for FieldString testing
func setupFieldStringCharMaps() {
	// Basic ASCII character mapping for testing
	usMap := make(map[uint]rune)
	usReverseMap := make(map[rune]uint)

	// Add some basic characters
	chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789 "
	for i, char := range chars {
		byteVal := uint(0x30 + i) // Start from 0x30 to avoid command bytes
		usMap[byteVal] = char
		usReverseMap[char] = byteVal
	}

	// Add specific test mappings
	usMap[0x50] = 'A'
	usMap[0x51] = 'B'
	usMap[0x52] = 'C'
	usMap[0x53] = 'D'
	usMap[0x54] = 'E'
	usReverseMap['A'] = 0x50
	usReverseMap['B'] = 0x51
	usReverseMap['C'] = 0x52
	usReverseMap['D'] = 0x53
	usReverseMap['E'] = 0x54

	ffxencoding.SetCharMap(common.GameVersionFFX, "us", usMap, usReverseMap)
}
