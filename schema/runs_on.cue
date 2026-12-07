package schema

// RepoConfig defines the structure of a runs-on.yml configuration file
#RepoConfig: {
	// Optional reference to another repository's config to extend
	_extends?: string

	// Map of runner specifications
	runners?: {
		[string]: #RunnerSpec
	}

	// Map of image specifications
	images?: {
		[string]: #ImageSpec
	}

	// Map of pool specifications
	pools?: {
		[=~"^[a-z0-9_-]+$"]: #PoolSpec
	}

	// If pools exist, runners map must exist (cannot be optional)
	if pools != _|_ {
		runners: {
			[string]: #RunnerSpec
		}
	}

	// List of admin usernames
	admins?: [...string]

	// Allow additional fields (for forward compatibility)
	...
}

// RunnerSpec defines a runner configuration
#RunnerSpec: {
	// Optional unique identifier for the runner
	id?: string

	// Compute backend ("ec2" by default when omitted, "lambda", or "byoc/<group>")
	backend?: #BackendValue

	// Built-in or repository runner name to inherit settings from
	inherit?: string

	// CPU count(s) - single int or array of ints (e.g., 2 or [2, 4])
	cpu?: #IntArray

	// RAM in GB - single int or array of ints (e.g., 16 or [16, 32])
	ram?: #IntArray

	// Memory size for Lambda MicroVM runners ("2gb" by default when backend is "lambda")
	size?: #SizeValue

	// Guest platform for BYOC runners
	platform?: #PlatformValue

	// Disk size (DEPRECATED and ignored: use volume instead)
	disk?: string

	// Volume specification: format: size:type:throughput:iops
	// e.g., "80gb:gp3:125mibps:3000iops"
	volume?: string

	// Sticky disk specification: optional lineage name, size, and volume settings
	// e.g., "20gb" or "go-cache:20gb:gp3:750mibps:6000iops:lazy-init"
	sticky?: string

	// Retry configuration - boolean, single string, or array of strings (e.g., false or ["always", "on-failure"])
	retry?: #StringArray | bool

	// Extra features - single string or array of strings (e.g., "s3-cache" or ["s3-cache", "tmpfs"])
	extras?: #StringArray

	// SSH access configuration (bool or string "true"/"false")
	ssh?: #BoolOrString

	// Nested virtualization configuration (bool or string "true"/"false")
	"nested-virt"?: #BoolOrString

	// Private network configuration (bool or string "true"/"false")
	private?: #BoolOrString

	// Spot instance configuration
	// Values: "false", "never", "true", "only", "pco", "price-capacity-optimized",
	//         "lp", "lowest-price", "co", "capacity-optimized",
	//         "cop", "capacity-optimized-prioritized"
	// Prioritized Spot requires exact instance types in family, in preference order.
	// "only" never falls back to on-demand: the job waits for Spot capacity.
	spot?: #SpotValue

	// Instance family - single string or array of strings (e.g., "c7a" or ["c7a", "m7a"])
	family?: #StringArray

	// Image reference
	image?: string

	// Preinstall script
	preinstall?: string

	// Prerun script
	prerun?: string

	// Tags for the runner
	tags?: #StringArray

	// Availability zones the runner launches in, by name (e.g., "eu-west-1a")
	// or zone ID (e.g., "euw1-az1"): single string or array of strings
	zone?: #StringArray
}

// ImageSpec defines an image configuration
#ImageSpec: {
	// Optional unique identifier
	id?: string

	// Platform (e.g., "linux", "windows")
	platform?: string

	// Architecture (e.g., "x64", "arm64")
	arch?: string

	// Image name
	name?: string

	// Image owner
	owner?: string

	// Preinstall script
	preinstall?: string

	// Prerun script
	prerun?: string

	// AMI ID
	ami?: string

	// Tags for the image
	tags?: {
		[string]: string
	}
}

	// PoolSpec defines a pool configuration
	#PoolSpec: {
		// Pool version
	version?: string

	// Environment name (defaults to "production" if not set)
	env?: string

	// Environment name (DEPRECATED: use env instead)
	environment?: string

	// Timezone (defaults to "UTC" if not set)
	timezone?: string

	// Schedule configuration
	schedule?: [...#PoolSchedule]

	// Runner reference (required)
	runner: string & != ""
}

// Helper to validate runner exists in runners map
#ValidateRunnerExists: {
	runner: string
	runners: {
		[string]: #RunnerSpec
	}
	_validation: runners[runner] & #RunnerSpec
}

// PoolSchedule defines a schedule entry for a pool
#PoolSchedule: {
	// Schedule name (required, cannot be empty)
	name: string & != ""

	// Number of stopped instances
	stopped: int & >=0

	// Number of hot instances
	hot: int & >=0

	// Optional match criteria
	match?: #ScheduleMatch
}

// ScheduleMatch defines time-based matching criteria
#ScheduleMatch: {
	// Days of the week (e.g., ["monday", "tuesday"])
	day?: [...string]

	// Time ranges (e.g., ["22:00", "06:00"])
	time?: [...string]
}

// IntArray can be a single int or an array of ints (e.g., 2 or [2, 4])
#IntArray: int | [...int]

// StringArray can be a single string or an array of strings (e.g., "c7a" or ["c7a", "m7a"])
#StringArray: string | [...string]

// BoolOrString can be a bool or string "true"/"false"
#BoolOrString: bool | "true" | "false"

// SpotValue defines valid spot instance configuration values
// Note: Boolean values (false/true) are automatically normalized to strings ("false"/"true") during validation
#SpotValue: "false" | "never" | "true" | "only" | "pco" | "price-capacity-optimized" | "lp" | "lowest-price" | "co" | "capacity-optimized" | "cop" | "capacity-optimized-prioritized"

// BackendValue defines valid runner compute backends
#BackendValue: "ec2" | "lambda" | =~"^byoc/[a-z0-9][a-z0-9._-]{0,62}$"

// SizeValue defines valid Lambda MicroVM memory sizes
#SizeValue: "512mb" | "1gb" | "2gb" | "4gb" | "8gb"

// PlatformValue defines valid BYOC guest platforms
#PlatformValue: "linux/x64" | "linux/arm64" | "macos/arm64" | "windows/x64"

// Main schema entry point
#Config: #RepoConfig
