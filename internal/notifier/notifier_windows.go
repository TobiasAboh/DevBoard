//go:build windows

package notifier

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"syscall"
)

// Send displays a native Windows desktop toast notification.
func Send(n Notification) error {
	titleEscaped := strings.ReplaceAll(n.Title, "'", "''")
	msgEscaped := strings.ReplaceAll(n.Message, "'", "''")

	psScript := fmt.Sprintf(`
$appId = '{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe'
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
$template = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02)
$textNodes = $template.GetElementsByTagName('text')
$textNodes.Item(0).AppendChild($template.CreateTextNode('%s')) | Out-Null
$textNodes.Item(1).AppendChild($template.CreateTextNode('%s')) | Out-Null
$notifier = [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($appId)
$notification = [Windows.UI.Notifications.ToastNotification]::new($template)
$notifier.Show($notification)
`, titleEscaped, msgEscaped)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", psScript)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := cmd.Run(); err != nil {
		log.Printf("[Notifier] Windows desktop toast notice: %v", err)
		return err
	}
	return nil
}
