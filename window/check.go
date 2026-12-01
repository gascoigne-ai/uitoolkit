package window

import (
	"errors"
	"fmt"
)

// Feature is an option a platform may be unable to honor. Title and Size are
// not features: every window has them.
type Feature uint8

// The features, in the order Check reports them.
const (
	FeatureResizable Feature = iota + 1
	FeatureMinSize
	FeatureFullscreen
	FeatureIcon
)

// featureNames holds the Go name of the option of each feature.
var featureNames = [...]string{
	FeatureResizable:  "Resizable",
	FeatureMinSize:    "MinSize",
	FeatureFullscreen: "Fullscreen",
	FeatureIcon:       "Icon",
}

// String returns the name of the option that asks for the feature.
func (feature Feature) String() string {
	if int(feature) >= len(featureNames) {
		return fmt.Sprintf("Feature(%d)", uint8(feature))
	}
	return featureNames[feature]
}

// UnsupportedError says a platform cannot honor an option that was asked for.
// It wraps errors.ErrUnsupported.
type UnsupportedError struct {
	Feature  Feature // the option that was asked for
	Platform string  // what lacks it, e.g. "the wgpu renderer on X11"
}

// Error describes the missing feature and the platform.
func (err *UnsupportedError) Error() string {
	return fmt.Sprintf("window: %s is not supported by %s", err.Feature, err.Platform)
}

// Unwrap returns errors.ErrUnsupported.
func (err *UnsupportedError) Unwrap() error { return errors.ErrUnsupported }

// Asked lists the features set away from their default, in Feature order.
func (config Config) Asked() []Feature {
	var asked []Feature
	if config.resizable {
		asked = append(asked, FeatureResizable)
	}
	if config.minWidth != 0 || config.minHeight != 0 {
		asked = append(asked, FeatureMinSize)
	}
	if config.fullscreen {
		asked = append(asked, FeatureFullscreen)
	}
	if len(config.icon) > 0 {
		asked = append(asked, FeatureIcon)
	}
	return asked
}

// Check is what a Runner calls first in Run. It returns a plain error for a
// size that no window can have: a side of Size below 1, a side of MinSize
// below 0, or a MinSize larger than Size. Then it returns an *UnsupportedError
// for the first asked feature missing from supported. platform names the
// renderer and system for the message, as "the wgpu renderer on X11".
func (config Config) Check(platform string, supported ...Feature) error {
	if config.width < 1 || config.height < 1 {
		return fmt.Errorf("window: size %dx%d must be at least 1x1", config.width, config.height)
	}
	if config.minWidth < 0 || config.minHeight < 0 {
		return fmt.Errorf("window: minimum size %dx%d must not be negative", config.minWidth, config.minHeight)
	}
	if config.minWidth > config.width || config.minHeight > config.height {
		return fmt.Errorf("window: minimum size %dx%d is larger than size %dx%d",
			config.minWidth, config.minHeight, config.width, config.height)
	}
	for _, feature := range config.Asked() {
		if !contains(supported, feature) {
			return &UnsupportedError{Feature: feature, Platform: platform}
		}
	}
	return nil
}

func contains(features []Feature, feature Feature) bool {
	for _, candidate := range features {
		if candidate == feature {
			return true
		}
	}
	return false
}
