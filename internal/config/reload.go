package config

import (
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

// Watch 监听配置文件变更并热加载（修改 yaml 后无需重启进程）。

// Watch 监听配置文件变更并热加载（修改 yaml 后无需重启进程）。
// path: 配置文件路径
// onReload: 配置变更后的回调函数
// 用于检测并热加载配置文件变更
func Watch(path string, onReload func(Config)) {
	// 获取配置文件的绝对路径
	// 如果获取失败，则记录错误并返回
	absPath, err := filepath.Abs(path)
	if err != nil {
		logx.Errorf("config watch: resolve path %s: %v", path, err)
		return
	}
	// 获取配置文件的绝对路径
	// filepath.Abs 用于获取 path 的绝对路径，便于后续监听和日志描述
	// 如获取失败，输出错误日志并直接返回
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		logx.Errorf("config watch: create watcher: %v", err)
		return
	}

	// 使用 fsnotify.NewWatcher() 创建一个新的文件系统事件监听器
	// 如果创建失败，则记录错误并返回
	// watcher 可以用于后续监听配置文件所在目录的更改事件
	dir := filepath.Dir(absPath)
	if err = watcher.Add(dir); err != nil {
		logx.Errorf("config watch: watch dir %s: %v", dir, err)
		_ = watcher.Close()
		return
	}
	// 监听配置文件目录的变更，协程启动前完成 watcher 的 Add 操作
	// watcher.Add 只指定了目录，后续还需判断变更的文件是否为目标配置文件（即 absPath）
	// 这样可以避免仅监听文件，导致配置文件被替换时监听失效（如 mv 或重命名触发覆盖）
	// 初始化完成后会进入go func启动的热加载循环
	go func() {
		defer watcher.Close()
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Name != absPath {
					continue
				}
				if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) == 0 {
					continue
				}
				var next Config
				if err := conf.Load(absPath, &next, conf.UseEnv()); err != nil {
					logx.Errorf("config reload failed: %v", err)
					continue
				}
				onReload(next)
				logx.Infof("config reloaded from %s (version=%s port=%d)", absPath, next.Version, next.Port)
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				logx.Errorf("config watch error: %v", err)
			}
		}
	}()

	logx.Infof("config hot reload enabled, watching %s", absPath)
}
