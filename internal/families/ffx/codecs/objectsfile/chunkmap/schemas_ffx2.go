package chunkmap

import (
	"ffresources/internal/families/ffx/codecs/objectsfile/schema/ffx2"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// registerFFX2Schemas registra todos os schemas chunkmap de FFX-2. A chave do
// registro é "ffx2/<patternPath>" e o patternPath aponta para battle/kernel.
func registerFFX2Schemas() {
	registerSchema("ffx2/battle/kernel/command.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.PCommand](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.PCommand](env, v, "battle/kernel/command.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.PCommand](env, v, "battle/kernel/command.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.PCommand](env, v, "battle/kernel/command.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.PCommand](env, v, "battle/kernel/command.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.PCommand](env, v, "battle/kernel/command.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/item.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.Item](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.Item](env, v, "battle/kernel/item.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.Item](env, v, "battle/kernel/item.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.Item](env, v, "battle/kernel/item.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.Item](env, v, "battle/kernel/item.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.Item](env, v, "battle/kernel/item.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/important.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.KeyItem](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.KeyItem](env, v, "battle/kernel/important.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.KeyItem](env, v, "battle/kernel/important.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.KeyItem](env, v, "battle/kernel/important.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.KeyItem](env, v, "battle/kernel/important.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.KeyItem](env, v, "battle/kernel/important.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/accessory.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.Accessory](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.Accessory](env, v, "battle/kernel/accessory.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.Accessory](env, v, "battle/kernel/accessory.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.Accessory](env, v, "battle/kernel/accessory.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.Accessory](env, v, "battle/kernel/accessory.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.Accessory](env, v, "battle/kernel/accessory.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/job.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.Job](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.Job](env, v, "battle/kernel/job.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.Job](env, v, "battle/kernel/job.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.Job](env, v, "battle/kernel/job.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.Job](env, v, "battle/kernel/job.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.Job](env, v, "battle/kernel/job.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/plate.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.Plate](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.Plate](env, v, "battle/kernel/plate.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.Plate](env, v, "battle/kernel/plate.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.Plate](env, v, "battle/kernel/plate.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.Plate](env, v, "battle/kernel/plate.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.Plate](env, v, "battle/kernel/plate.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/a_ability.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.AutoAbility](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.AutoAbility](env, v, "battle/kernel/a_ability.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.AutoAbility](env, v, "battle/kernel/a_ability.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.AutoAbility](env, v, "battle/kernel/a_ability.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.AutoAbility](env, v, "battle/kernel/a_ability.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.AutoAbility](env, v, "battle/kernel/a_ability.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/menu_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.MenuTxt](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.MenuTxt](env, v, "battle/kernel/menu_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.MenuTxt](env, v, "battle/kernel/menu_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.MenuTxt](env, v, "battle/kernel/menu_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.MenuTxt](env, v, "battle/kernel/menu_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.MenuTxt](env, v, "battle/kernel/menu_txt.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/btlend_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.BtlEndTxt](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.BtlEndTxt](env, v, "battle/kernel/btlend_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.BtlEndTxt](env, v, "battle/kernel/btlend_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.BtlEndTxt](env, v, "battle/kernel/btlend_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.BtlEndTxt](env, v, "battle/kernel/btlend_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.BtlEndTxt](env, v, "battle/kernel/btlend_txt.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/monster.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.Monster](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.Monster](env, v, "battle/kernel/monster.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.Monster](env, v, "battle/kernel/monster.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.Monster](env, v, "battle/kernel/monster.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.Monster](env, v, "battle/kernel/monster.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.Monster](env, v, "battle/kernel/monster.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/monster2.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.Monster2](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.Monster2](env, v, "battle/kernel/monster2.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.Monster2](env, v, "battle/kernel/monster2.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.Monster2](env, v, "battle/kernel/monster2.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.Monster2](env, v, "battle/kernel/monster2.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.Monster2](env, v, "battle/kernel/monster2.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/oversoul.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.Oversoul](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.Oversoul](env, v, "battle/kernel/oversoul.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.Oversoul](env, v, "battle/kernel/oversoul.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.Oversoul](env, v, "battle/kernel/oversoul.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.Oversoul](env, v, "battle/kernel/oversoul.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.Oversoul](env, v, "battle/kernel/oversoul.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/monmagic.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.MCommand](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.MCommand](env, v, "battle/kernel/monmagic.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.MCommand](env, v, "battle/kernel/monmagic.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.MCommand](env, v, "battle/kernel/monmagic.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.MCommand](env, v, "battle/kernel/monmagic.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.MCommand](env, v, "battle/kernel/monmagic.bin", rows)
		})

	registerSchema("ffx2/battle/kernel/btl_txt.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.BtlTxt](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.BtlTxt](env, v, "battle/kernel/btl_txt.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.BtlTxt](env, v, "battle/kernel/btl_txt.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.BtlTxt](env, v, "battle/kernel/btl_txt.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.BtlTxt](env, v, "battle/kernel/btl_txt.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.BtlTxt](env, v, "battle/kernel/btl_txt.bin", rows)
		})
}
