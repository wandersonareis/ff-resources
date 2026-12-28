package chunkmap

import (
	"ffresources/internal/families/ffx/codecs/objectsfile/schema/ffx2"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// registerLastMissSchemas registra todos os schemas chunkmap de LastMission.
// A chave do registro é "lastmiss/<patternPath>" e o patternPath já inclui o
// diretório lastmiss/kernel (os binários ficam sob a raiz de FFX-2).
func registerLastMissSchemas() {
	registerSchema("lastmiss/kernel/lm_accesary.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmAccesary](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmAccesary](env, v, "lastmiss/kernel/lm_accesary.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmAccesary](env, v, "lastmiss/kernel/lm_accesary.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmAccesary](env, v, "lastmiss/kernel/lm_accesary.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmAccesary](env, v, "lastmiss/kernel/lm_accesary.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmAccesary](env, v, "lastmiss/kernel/lm_accesary.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_command.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmCommand](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmCommand](env, v, "lastmiss/kernel/lm_command.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmCommand](env, v, "lastmiss/kernel/lm_command.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmCommand](env, v, "lastmiss/kernel/lm_command.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmCommand](env, v, "lastmiss/kernel/lm_command.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmCommand](env, v, "lastmiss/kernel/lm_command.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_monmagic.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmMonMagic](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmMonMagic](env, v, "lastmiss/kernel/lm_monmagic.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmMonMagic](env, v, "lastmiss/kernel/lm_monmagic.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmMonMagic](env, v, "lastmiss/kernel/lm_monmagic.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmMonMagic](env, v, "lastmiss/kernel/lm_monmagic.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmMonMagic](env, v, "lastmiss/kernel/lm_monmagic.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_monster.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmMonster](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmMonster](env, v, "lastmiss/kernel/lm_monster.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmMonster](env, v, "lastmiss/kernel/lm_monster.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmMonster](env, v, "lastmiss/kernel/lm_monster.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmMonster](env, v, "lastmiss/kernel/lm_monster.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmMonster](env, v, "lastmiss/kernel/lm_monster.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_item.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmItem](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmItem](env, v, "lastmiss/kernel/lm_item.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmItem](env, v, "lastmiss/kernel/lm_item.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmItem](env, v, "lastmiss/kernel/lm_item.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmItem](env, v, "lastmiss/kernel/lm_item.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmItem](env, v, "lastmiss/kernel/lm_item.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_dress.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmDress](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmDress](env, v, "lastmiss/kernel/lm_dress.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmDress](env, v, "lastmiss/kernel/lm_dress.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmDress](env, v, "lastmiss/kernel/lm_dress.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmDress](env, v, "lastmiss/kernel/lm_dress.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmDress](env, v, "lastmiss/kernel/lm_dress.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_trap.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmTrap](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmTrap](env, v, "lastmiss/kernel/lm_trap.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmTrap](env, v, "lastmiss/kernel/lm_trap.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmTrap](env, v, "lastmiss/kernel/lm_trap.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmTrap](env, v, "lastmiss/kernel/lm_trap.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmTrap](env, v, "lastmiss/kernel/lm_trap.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_mes.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmMes](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmMes](env, v, "lastmiss/kernel/lm_mes.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmMes](env, v, "lastmiss/kernel/lm_mes.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmMes](env, v, "lastmiss/kernel/lm_mes.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmMes](env, v, "lastmiss/kernel/lm_mes.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmMes](env, v, "lastmiss/kernel/lm_mes.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_player.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmPlayer](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmPlayer](env, v, "lastmiss/kernel/lm_player.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmPlayer](env, v, "lastmiss/kernel/lm_player.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmPlayer](env, v, "lastmiss/kernel/lm_player.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmPlayer](env, v, "lastmiss/kernel/lm_player.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmPlayer](env, v, "lastmiss/kernel/lm_player.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_warehouse.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmWarehouse](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmWarehouse](env, v, "lastmiss/kernel/lm_warehouse.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmWarehouse](env, v, "lastmiss/kernel/lm_warehouse.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmWarehouse](env, v, "lastmiss/kernel/lm_warehouse.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmWarehouse](env, v, "lastmiss/kernel/lm_warehouse.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmWarehouse](env, v, "lastmiss/kernel/lm_warehouse.bin", rows)
		})

	registerSchema("lastmiss/kernel/lm_floorname.bin",
		func(env *common.Env, v common.GameVersion, p string) (dto.Collection, error) {
			return loadGeneric[ffx2.LmFloorName](env, v, p)
		},
		func(env *common.Env, v common.GameVersion, p string, src common.FileSource) (dto.Collection, error) {
			return loadGenericFrom[ffx2.LmFloorName](env, v, "lastmiss/kernel/lm_floorname.bin", src)
		},
		func(env *common.Env, v common.GameVersion, e dto.FileEntry) error {
			return applyGeneric[ffx2.LmFloorName](env, v, "lastmiss/kernel/lm_floorname.bin", e)
		},
		func(env *common.Env, v common.GameVersion, data []byte) (dto.Collection, error) {
			return loadGenericFromBytes[ffx2.LmFloorName](env, v, "lastmiss/kernel/lm_floorname.bin", data)
		},
		func(env *common.Env, v common.GameVersion, data []byte, rows []dto.TextRow) ([]byte, error) {
			return rebuildGeneric[ffx2.LmFloorName](env, v, "lastmiss/kernel/lm_floorname.bin", data, rows)
		},
		func(env *common.Env, v common.GameVersion, p string, rows []dto.TextRow) (int, error) {
			return measureGeneric[ffx2.LmFloorName](env, v, "lastmiss/kernel/lm_floorname.bin", rows)
		})
}
