package models

import _ "unsafe"

func shopVersion() string {
	return "1.0"
}

//go:linkname GetShopVersion projectShop/models.shopVersion
func GetShopVersion() string
