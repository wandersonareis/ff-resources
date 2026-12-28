package chunkmap

import (
	"ffresources/internal/families/ffx/codecs/objectsfile/schema/ffx"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// registerFFXSchemas registra todos os schemas chunkmap de FFX. A chave do
// registro é "ffx/<patternPath>" e o patternPath aponta para battle/kernel.
func registerFFXSchemas() {
	registerSchema("ffx/battle/kernel/command.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.Command](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.Command](env, v, "battle/kernel/command.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.Command](env, v, "battle/kernel/command.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.Command](env, v, "battle/kernel/command.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.Command](env, v, "battle/kernel/command.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.Command](env, v, "battle/kernel/command.bin", rows)
		})

	registerSchema("ffx/battle/kernel/item.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.Command](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.Command](env, v, "battle/kernel/item.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.Command](env, v, "battle/kernel/item.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.Command](env, v, "battle/kernel/item.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.Command](env, v, "battle/kernel/item.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.Command](env, v, "battle/kernel/item.bin", rows)
		})

	registerSchema("ffx/battle/kernel/important.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.KeyItem](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.KeyItem](env, v, "battle/kernel/important.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.KeyItem](env, v, "battle/kernel/important.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.KeyItem](env, v, "battle/kernel/important.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.KeyItem](env, v, "battle/kernel/important.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.KeyItem](env, v, "battle/kernel/important.bin", rows)
		})

	registerSchema("ffx/battle/kernel/a_ability.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.AutoAbility](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.AutoAbility](env, v, "battle/kernel/a_ability.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.AutoAbility](env, v, "battle/kernel/a_ability.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.AutoAbility](env, v, "battle/kernel/a_ability.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.AutoAbility](env, v, "battle/kernel/a_ability.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.AutoAbility](env, v, "battle/kernel/a_ability.bin", rows)
		})

	registerSchema("ffx/battle/kernel/panel.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.SphereGridNodeType](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.SphereGridNodeType](env, v, "battle/kernel/panel.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.SphereGridNodeType](env, v, "battle/kernel/panel.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.SphereGridNodeType](env, v, "battle/kernel/panel.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.SphereGridNodeType](env, v, "battle/kernel/panel.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.SphereGridNodeType](env, v, "battle/kernel/panel.bin", rows)
		})

	registerSchema("ffx/battle/kernel/sphere.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.Sphere](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.Sphere](env, v, "battle/kernel/sphere.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.Sphere](env, v, "battle/kernel/sphere.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.Sphere](env, v, "battle/kernel/sphere.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.Sphere](env, v, "battle/kernel/sphere.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.Sphere](env, v, "battle/kernel/sphere.bin", rows)
		})

	registerSchema("ffx/battle/kernel/monmagic1.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.MonMagic](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.MonMagic](env, v, "battle/kernel/monmagic1.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.MonMagic](env, v, "battle/kernel/monmagic1.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.MonMagic](env, v, "battle/kernel/monmagic1.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.MonMagic](env, v, "battle/kernel/monmagic1.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.MonMagic](env, v, "battle/kernel/monmagic1.bin", rows)
		})

	registerSchema("ffx/battle/kernel/monmagic2.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.MonMagic](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.MonMagic](env, v, "battle/kernel/monmagic2.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.MonMagic](env, v, "battle/kernel/monmagic2.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.MonMagic](env, v, "battle/kernel/monmagic2.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.MonMagic](env, v, "battle/kernel/monmagic2.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.MonMagic](env, v, "battle/kernel/monmagic2.bin", rows)
		})

	registerSchema("ffx/battle/kernel/monster1.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.MonStats](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.MonStats](env, v, "battle/kernel/monster1.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.MonStats](env, v, "battle/kernel/monster1.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.MonStats](env, v, "battle/kernel/monster1.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.MonStats](env, v, "battle/kernel/monster1.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.MonStats](env, v, "battle/kernel/monster1.bin", rows)
		})

	registerSchema("ffx/battle/kernel/monster2.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.MonStats](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.MonStats](env, v, "battle/kernel/monster2.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.MonStats](env, v, "battle/kernel/monster2.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.MonStats](env, v, "battle/kernel/monster2.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.MonStats](env, v, "battle/kernel/monster2.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.MonStats](env, v, "battle/kernel/monster2.bin", rows)
		})

	registerSchema("ffx/battle/kernel/monster3.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.MonStats](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.MonStats](env, v, "battle/kernel/monster3.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.MonStats](env, v, "battle/kernel/monster3.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.MonStats](env, v, "battle/kernel/monster3.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.MonStats](env, v, "battle/kernel/monster3.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.MonStats](env, v, "battle/kernel/monster3.bin", rows)
		})

	registerSchema("ffx/battle/kernel/btl_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.HelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.HelpText](env, v, "battle/kernel/btl_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.HelpText](env, v, "battle/kernel/btl_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.HelpText](env, v, "battle/kernel/btl_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.HelpText](env, v, "battle/kernel/btl_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.HelpText](env, v, "battle/kernel/btl_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/arms_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/arms_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/arms_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/arms_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/arms_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/arms_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/btlend_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/btlend_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/btlend_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/btlend_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/btlend_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/btlend_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/build_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/build_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/build_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/build_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/build_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/build_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/config_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/config_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/config_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/config_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/config_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/config_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/item_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/item_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/item_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/item_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/item_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/item_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/menu_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/menu_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/menu_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/menu_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/menu_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/menu_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/mmain_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/mmain_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/mmain_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/mmain_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/mmain_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/mmain_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/name_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/name_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/name_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/name_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/name_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/name_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/save_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/save_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/save_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/save_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/save_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/save_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/status_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/status_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/status_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/status_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/status_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/status_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/summon_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.NameHelpText](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.NameHelpText](env, v, "battle/kernel/summon_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.NameHelpText](env, v, "battle/kernel/summon_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.NameHelpText](env, v, "battle/kernel/summon_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.NameHelpText](env, v, "battle/kernel/summon_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.NameHelpText](env, v, "battle/kernel/summon_txt.bin", rows)
		})

	registerSchema("ffx/battle/kernel/ply_rom.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.PlyRom](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.PlyRom](env, v, "battle/kernel/ply_rom.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.PlyRom](env, v, "battle/kernel/ply_rom.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.PlyRom](env, v, "battle/kernel/ply_rom.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.PlyRom](env, v, "battle/kernel/ply_rom.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.PlyRom](env, v, "battle/kernel/ply_rom.bin", rows)
		})

	registerSchema("ffx/battle/kernel/ply_save.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx.PlySave](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx.PlySave](env, v, "battle/kernel/ply_save.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx.PlySave](env, v, "battle/kernel/ply_save.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx.PlySave](env, v, "battle/kernel/ply_save.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx.PlySave](env, v, "battle/kernel/ply_save.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx.PlySave](env, v, "battle/kernel/ply_save.bin", rows)
		})
}
