// SPDX-FileCopyrightText: 2026 link-fgfgui
// SPDX-License-Identifier: LGPL-3.0-or-later WITH LGPL-3.0-linking-exception

//go:build !no_curseforge_cdn_fallback

package providers

import (
	"net/url"
	"strconv"
	"strings"
)

const curseForgeCDNFallbackEnabled = true

// CurseForgeDownloadURL reconstructs the public CDN URL used by CurseForge
// when the API omits a file's direct download URL.
func CurseForgeDownloadURL(fileID, fileName string) string {
	fileID = strings.TrimSpace(fileID)
	fileName = strings.TrimSpace(fileName)
	if len(fileID) <= 4 || fileName == "" {
		return ""
	}
	id, err := strconv.ParseUint(fileID, 10, 64)
	if err != nil {
		return ""
	}
	return "https://edge.forgecdn.net/files/" + strconv.FormatUint(id/1000, 10) + "/" + strconv.FormatUint(id%1000, 10) + "/" + url.PathEscape(fileName)
}
