use std::fs;
use std::path::PathBuf;
use std::process::{Child, Command};
use std::sync::Mutex;
use tauri::{Manager, RunEvent, State};

struct TunnelState {
    child: Mutex<Option<Child>>,
    proxy_enabled: Mutex<bool>,
}

fn config_file_path(app: &tauri::AppHandle) -> Result<PathBuf, String> {
    let dir = app
        .path()
        .app_config_dir()
        .map_err(|e| format!("获取配置目录失败: {e}"))?;
    fs::create_dir_all(&dir).map_err(|e| format!("创建配置目录失败: {e}"))?;
    Ok(dir.join("sing-box.json"))
}

fn set_system_proxy(enable: bool, port: u16) {
    #[cfg(target_os = "macos")]
    {
        // 自动遍历常见 macOS 网络服务（Wi-Fi / Ethernet）设置或关闭代理
        for svc in ["Wi-Fi", "Ethernet", "USB 10/100/1000 LAN"] {
            if enable {
                let _ = Command::new("networksetup")
                    .args(["-setwebproxy", svc, "127.0.0.1", &port.to_string()])
                    .output();
                let _ = Command::new("networksetup")
                    .args(["-setsecurewebproxy", svc, "127.0.0.1", &port.to_string()])
                    .output();
                let _ = Command::new("networksetup")
                    .args(["-setsocksfirewallproxy", svc, "127.0.0.1", &port.to_string()])
                    .output();
            } else {
                let _ = Command::new("networksetup")
                    .args(["-setwebproxystate", svc, "off"])
                    .output();
                let _ = Command::new("networksetup")
                    .args(["-setsecurewebproxystate", svc, "off"])
                    .output();
                let _ = Command::new("networksetup")
                    .args(["-setsocksfirewallproxystate", svc, "off"])
                    .output();
            }
        }
    }

    #[cfg(target_os = "windows")]
    {
        let key = r"HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings";
        if enable {
            let _ = Command::new("reg")
                .args(["add", key, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "1", "/f"])
                .output();
            let _ = Command::new("reg")
                .args([
                    "add",
                    key,
                    "/v",
                    "ProxyServer",
                    "/t",
                    "REG_SZ",
                    "/d",
                    &format!("127.0.0.1:{port}"),
                    "/f",
                ])
                .output();
        } else {
            let _ = Command::new("reg")
                .args(["add", key, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "0", "/f"])
                .output();
        }
    }
}

fn cleanup_tunnel(state: &TunnelState) {
    if let Ok(mut guard) = state.child.lock() {
        if let Some(mut child) = guard.take() {
            let _ = child.kill();
            let _ = child.wait();
        }
    }
    if let Ok(mut p) = state.proxy_enabled.lock() {
        if *p {
            set_system_proxy(false, 0);
            *p = false;
        }
    }
}

fn resolve_singbox_bin() -> &'static str {
    for candidate in ["/opt/homebrew/bin/sing-box", "/usr/local/bin/sing-box"] {
        if std::path::Path::new(candidate).exists() {
            return candidate;
        }
    }
    "sing-box"
}

#[tauri::command]
fn start_tunnel(
    app: tauri::AppHandle,
    state: State<'_, TunnelState>,
    config_json: String,
    mode: String,
    local_port: u16,
) -> Result<(), String> {
    cleanup_tunnel(&state);

    let cfg_path = config_file_path(&app)?;
    fs::write(&cfg_path, config_json).map_err(|e| format!("写入 sing-box 配置失败: {e}"))?;

    let bin = resolve_singbox_bin();
    let child = Command::new(bin)
        .args(["run", "-c", cfg_path.to_string_lossy().as_ref()])
        .spawn()
        .map_err(|e| {
            format!(
                "启动 sing-box ({bin}) 失败（请确认已安装 sing-box 并在 PATH 中）: {e}"
            )
        })?;

    if let Ok(mut guard) = state.child.lock() {
        *guard = Some(child);
    }

    if mode == "proxy" {
        set_system_proxy(true, local_port);
        if let Ok(mut p) = state.proxy_enabled.lock() {
            *p = true;
        }
    }

    Ok(())
}

#[tauri::command]
fn stop_tunnel(state: State<'_, TunnelState>) -> Result<(), String> {
    cleanup_tunnel(&state);
    Ok(())
}

#[tauri::command]
fn tunnel_status(state: State<'_, TunnelState>) -> bool {
    if let Ok(mut guard) = state.child.lock() {
        if let Some(child) = guard.as_mut() {
            return child.try_wait().ok().flatten().is_none();
        }
    }
    false
}

#[tauri::command]
fn install_clash_verge_script(script: String) -> Result<String, String> {
    let mut candidates: Vec<PathBuf> = Vec::new();

    #[cfg(target_os = "macos")]
    if let Ok(home) = std::env::var("HOME") {
        let base = PathBuf::from(home).join("Library/Application Support");
        candidates.push(base.join("io.github.clash-verge-rev.clash-verge-rev"));
        candidates.push(base.join("clash-verge"));
    }

    #[cfg(target_os = "windows")]
    if let Ok(appdata) = std::env::var("APPDATA") {
        let base = PathBuf::from(appdata);
        candidates.push(base.join("io.github.clash-verge-rev.clash-verge-rev"));
        candidates.push(base.join("clash-verge"));
    }

    #[cfg(all(unix, not(target_os = "macos")))]
    if let Ok(home) = std::env::var("HOME") {
        let base = PathBuf::from(home);
        candidates.push(base.join(".local/share/io.github.clash-verge-rev.clash-verge-rev"));
        candidates.push(base.join(".config/clash-verge"));
    }

    let target_dir = candidates
        .into_iter()
        .find(|p| p.exists())
        .ok_or_else(|| {
            "未检测到本机 Clash Verge 配置目录，请改用「一键导入 Clash」或手动粘贴扩展脚本"
                .to_string()
        })?;

    let profiles_dir = target_dir.join("profiles");
    fs::create_dir_all(&profiles_dir)
        .map_err(|e| format!("创建 Clash Verge profiles 目录失败: {e}"))?;

    let script_path = profiles_dir.join("Script.js");
    if script_path.exists() {
        let backup_path = profiles_dir.join("Script.js.bak");
        let _ = fs::copy(&script_path, &backup_path);
    }

    fs::write(&script_path, script)
        .map_err(|e| format!("写入 Clash Verge 全局扩展脚本失败: {e}"))?;

    Ok(script_path.to_string_lossy().to_string())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    let app = tauri::Builder::default()
        .manage(TunnelState {
            child: Mutex::new(None),
            proxy_enabled: Mutex::new(false),
        })
        .invoke_handler(tauri::generate_handler![
            start_tunnel,
            stop_tunnel,
            tunnel_status,
            install_clash_verge_script
        ])
        .build(tauri::generate_context!())
        .expect("构建 Tauri 应用失败");

    app.run(|app_handle, event| {
        if let RunEvent::Exit = event {
            let state = app_handle.state::<TunnelState>();
            cleanup_tunnel(&state);
        }
    });
}
