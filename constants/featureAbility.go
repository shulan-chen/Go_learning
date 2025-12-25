package constants

type MtpFeatureType uint32

// 支持的特性列表(注意特性值不能改动)
//
//go:generate stringer -type MtpFeatureType -output msip_feature_type_string.go
const (
	EFI_LAN_SUPPORT   MtpFeatureType = 0 // LAN的联通性检测支持
	EFI_WAN_SUPPORT   MtpFeatureType = 1 // WAN的联通性检测支持
	EFI_RELAY_SUPPORT MtpFeatureType = 2 // RELAY的联通性检测支持
	EFI_AGORA_SUPPORT MtpFeatureType = 3 // 声网支持
	EFI_FEC_SUPPORT   MtpFeatureType = 4 // FEC支持

	EFI_FEC_CMD_PROTECT       MtpFeatureType = 5  // FEC保护控制通道
	EFI_FEC_VIDEO_PROTECT     MtpFeatureType = 6  // FEC保护视频通道
	EFI_FEC_AUDIO_PROTECT     MtpFeatureType = 7  // FEC保护音频通道
	EFI_FEC_RDT_PROTECT       MtpFeatureType = 8  // FEC保护RDT通道
	EFI_FEC_RTC_VIDEO_PROTECT MtpFeatureType = 9  // FEC保护RTC视频通道
	EFI_FEC_RTC_AUDIO_PROTECT MtpFeatureType = 10 // FEC保护RTC音频通道
)

// protocol version == 1 时, 默认的featureAbility
const FEATURE_ABILITY_PROTOCOL_VERSION_1 uint32 = (1 << EFI_LAN_SUPPORT) | (1 << EFI_WAN_SUPPORT) | (1 << EFI_RELAY_SUPPORT)

// 所有 featureAbility 特性
const FEATURE_ABILITY_ALL uint32 = (1 << EFI_LAN_SUPPORT) | (1 << EFI_WAN_SUPPORT) |
	(1 << EFI_RELAY_SUPPORT) | (1 << EFI_AGORA_SUPPORT) | (1 << EFI_FEC_SUPPORT) |
	(1 << EFI_FEC_CMD_PROTECT) | (1 << EFI_FEC_VIDEO_PROTECT) | (1 << EFI_FEC_AUDIO_PROTECT) |
	(1 << EFI_FEC_RDT_PROTECT) | (1 << EFI_FEC_RTC_VIDEO_PROTECT) | (1 << EFI_FEC_RTC_AUDIO_PROTECT)
