package platform

import "os"

func CatalogMode(path string) (os.FileMode, error) { return catalogMode(path) }
func Publish(staged, destination string) error     { return publish(staged, destination) }
