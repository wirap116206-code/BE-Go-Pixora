
package config

import (
	"log"
	"os"
)

type ImageKitConfig struct {
	PublicKey  string
	PrivateKey string
	Endpoint   string
}

var ImageKit ImageKitConfig

func ConnectImageKit() {
	ImageKit = ImageKitConfig{
		PublicKey:  os.Getenv("IMAGEKIT_PUBLIC_KEY"),
		PrivateKey: os.Getenv("IMAGEKIT_PRIVATE_KEY"),
		Endpoint:   os.Getenv("IMAGEKIT_URL_ENDPOINT"),
	}

	if ImageKit.PrivateKey == "" || ImageKit.Endpoint == "" {
		log.Fatal("ImageKit configuration is missing")
	}

	log.Println("ImageKit configuration loaded successfully!")
}
