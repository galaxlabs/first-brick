package module

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	coredoctype "first-brick/internal/core/doctype"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InstallModule(databaseURL string, siteName string, modulesRoot string, moduleSlug string) error {
	loaded, err := loadBySlug(modulesRoot, moduleSlug)
	if err != nil {
		return err
	}

	pool, err := connect(databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := syncLoadedModule(pool, loaded); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = pool.Exec(ctx, `
		INSERT INTO core_installed_module (site_name, module_name, module_version, installed)
		VALUES ($1, $2, $3, TRUE)
		ON CONFLICT (site_name, module_name)
		DO UPDATE SET
			module_version = EXCLUDED.module_version,
			installed = TRUE,
			updated_at = NOW()
	`, siteName, loaded.Module.Name, loaded.Module.Version)
	if err != nil {
		return err
	}

	return recordModuleLog(ctx, pool, siteName, loaded.Module.Name, "module_install", "success", "Module installed")
}

func SyncModule(databaseURL string, modulesRoot string, moduleSlug string) error {
	loaded, err := loadBySlug(modulesRoot, moduleSlug)
	if err != nil {
		return err
	}

	pool, err := connect(databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := syncLoadedModule(pool, loaded); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return recordModuleLog(ctx, pool, "", loaded.Module.Name, "module_sync", "success", "Module synced")
}

func SyncModuleWithPool(pool *pgxpool.Pool, modulesRoot string, moduleSlug string) error {
	_, err := SyncModuleWithPoolSummary(pool, modulesRoot, moduleSlug)
	return err
}

func SyncModuleWithPoolSummary(pool *pgxpool.Pool, modulesRoot string, moduleSlug string) ([]SyncResult, error) {
	loaded, err := loadBySlug(modulesRoot, moduleSlug)
	if err != nil {
		return nil, err
	}

	results, err := syncLoadedModuleSummary(pool, loaded)
	if err != nil {
		return results, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return results, recordModuleLog(ctx, pool, "", loaded.Module.Name, "module_sync", "success", "Module synced")
}

func ListInstalledModules(databaseURL string) ([]InstalledModule, error) {
	pool, err := connect(databaseURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := pool.Query(ctx, `
		SELECT module_name, module_version, installed
		FROM core_installed_module
		WHERE installed = TRUE
		ORDER BY module_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var modules []InstalledModule
	for rows.Next() {
		var module InstalledModule
		if err := rows.Scan(&module.ModuleName, &module.ModuleVersion, &module.Installed); err != nil {
			return nil, err
		}
		modules = append(modules, module)
	}

	return modules, rows.Err()
}

func InstalledModuleNames(databaseURL string) (map[string]InstalledModule, error) {
	modules, err := ListInstalledModules(databaseURL)
	if err != nil {
		return nil, err
	}

	index := map[string]InstalledModule{}
	for _, module := range modules {
		index[module.ModuleName] = module
	}

	return index, nil
}

func loadBySlug(modulesRoot string, moduleSlug string) (LoadedModule, error) {
	modulePath := filepath.Join(modulesRoot, moduleSlug)
	module, err := LoadModule(modulePath)
	if err != nil {
		return LoadedModule{}, err
	}

	return LoadedModule{
		Slug:   moduleSlug,
		Path:   modulePath,
		Module: module,
	}, nil
}

func syncLoadedModule(pool *pgxpool.Pool, loaded LoadedModule) error {
	results, err := syncLoadedModuleSummary(pool, loaded)
	if err != nil {
		return err
	}
	for _, result := range results {
		if !result.Success {
			return errors.New(result.Message)
		}
	}
	return nil
}

func syncLoadedModuleSummary(pool *pgxpool.Pool, loaded LoadedModule) ([]SyncResult, error) {
	syncer := coredoctype.NewSyncer(pool)
	results := []SyncResult{}
	if err := syncer.SyncModule(loaded.Module.ToDocTypeModule()); err != nil {
		return results, err
	}

	files, err := moduleDocTypeFiles(loaded.Path)
	if err != nil {
		return results, err
	}

	for _, file := range files {
		doc, raw, err := readDocType(file)
		if err != nil {
			results = append(results, SyncResult{Name: filepath.Base(file), Path: filepath.ToSlash(file), Success: false, Message: err.Error()})
			continue
		}

		if err := syncer.SyncOne(file, hashBytes(raw), doc); err != nil {
			results = append(results, SyncResult{Name: doc.Name, Path: filepath.ToSlash(file), Success: false, Message: err.Error()})
			continue
		}
		results = append(results, SyncResult{Name: doc.Name, Path: filepath.ToSlash(file), Success: true, Message: "synced"})
	}

	return results, nil
}

func moduleDocTypeFiles(modulePath string) ([]string, error) {
	doctypeRoot := filepath.Join(modulePath, "doctype")
	var files []string

	if _, err := os.Stat(doctypeRoot); err != nil {
		return files, nil
	}

	err := filepath.WalkDir(doctypeRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		dir := filepath.Base(filepath.Dir(path))
		if filepath.Base(path) == dir+".json" {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func readDocType(path string) (coredoctype.DocTypeJSON, []byte, error) {
	var doc coredoctype.DocTypeJSON

	raw, err := os.ReadFile(path)
	if err != nil {
		return doc, nil, err
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return doc, raw, err
	}

	return doc, raw, nil
}

func hashBytes(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func recordModuleLog(ctx context.Context, pool *pgxpool.Pool, siteName string, moduleName string, migrationType string, status string, message string) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO core_migration_log (
			site_name,
			module_name,
			migration_name,
			migration_type,
			status,
			message
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, siteName, moduleName, fmt.Sprintf("%s:%s", migrationType, moduleName), migrationType, status, message)
	return err
}

func connect(databaseURL string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
