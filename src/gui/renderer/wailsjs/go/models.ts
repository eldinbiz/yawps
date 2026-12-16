export namespace composer {

	export class ComposerGlobalPackage {
	    name: string;
	    version: string;
	    constraint: string;
	    description: string;
	    homepage: string;
	    license: string[];
	    binaries: string[];
	    time: string;
	    isOutdated: boolean;
	    latest: string;

	    static createFrom(source: any = {}) {
	        return new ComposerGlobalPackage(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.constraint = source["constraint"];
	        this.description = source["description"];
	        this.homepage = source["homepage"];
	        this.license = source["license"];
	        this.binaries = source["binaries"];
	        this.time = source["time"];
	        this.isOutdated = source["isOutdated"];
	        this.latest = source["latest"];
	    }
	}
	export class ComposerOperationResult {
	    success: boolean;
	    output: string;
	    error?: string;

	    static createFrom(source: any = {}) {
	        return new ComposerOperationResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.output = source["output"];
	        this.error = source["error"];
	    }
	}
	export class ComposerStatus {
	    installed: boolean;
	    version: string;
	    releaseDate: string;
	    location: string;
	    pharPath: string;
	    isYawpsManaged: boolean;
	    latestVersion: string;
	    isUpToDate: boolean;
	    activePhp: string;
	    activePhpPath: string;
	    dependencySatisfied: boolean;
	    dependencyMessage: string;
	    composerHome: string;
	    globalBinDir: string;
	    isBinInPath: boolean;
	    isGlobalBinInPath: boolean;
	    packagesCount: number;

	    static createFrom(source: any = {}) {
	        return new ComposerStatus(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.installed = source["installed"];
	        this.version = source["version"];
	        this.releaseDate = source["releaseDate"];
	        this.location = source["location"];
	        this.pharPath = source["pharPath"];
	        this.isYawpsManaged = source["isYawpsManaged"];
	        this.latestVersion = source["latestVersion"];
	        this.isUpToDate = source["isUpToDate"];
	        this.activePhp = source["activePhp"];
	        this.activePhpPath = source["activePhpPath"];
	        this.dependencySatisfied = source["dependencySatisfied"];
	        this.dependencyMessage = source["dependencyMessage"];
	        this.composerHome = source["composerHome"];
	        this.globalBinDir = source["globalBinDir"];
	        this.isBinInPath = source["isBinInPath"];
	        this.isGlobalBinInPath = source["isGlobalBinInPath"];
	        this.packagesCount = source["packagesCount"];
	    }
	}
	export class ComposerUninstallResult {
	    success: boolean;
	    executablesDeleted: boolean;
	    pathCleaned: boolean;
	    cacheDeleted: boolean;
	    packagesPurged: boolean;
	    globalBinPathRemoved: boolean;
	    deletedPaths: string[];
	    message: string;

	    static createFrom(source: any = {}) {
	        return new ComposerUninstallResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.executablesDeleted = source["executablesDeleted"];
	        this.pathCleaned = source["pathCleaned"];
	        this.cacheDeleted = source["cacheDeleted"];
	        this.packagesPurged = source["packagesPurged"];
	        this.globalBinPathRemoved = source["globalBinPathRemoved"];
	        this.deletedPaths = source["deletedPaths"];
	        this.message = source["message"];
	    }
	}

}

export namespace golang {

	export class GoEnvEntry {
	    key: string;
	    value: string;
	    changed: boolean;
	    readOnly: boolean;
	    protectedReason?: string;
	    overrideScope?: string;
	    overrideValue?: string;
	    hasUserOverride: boolean;
	    hasSystemOverride: boolean;
	    description?: string;
	    presets?: string[];

	    static createFrom(source: any = {}) {
	        return new GoEnvEntry(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.changed = source["changed"];
	        this.readOnly = source["readOnly"];
	        this.protectedReason = source["protectedReason"];
	        this.overrideScope = source["overrideScope"];
	        this.overrideValue = source["overrideValue"];
	        this.hasUserOverride = source["hasUserOverride"];
	        this.hasSystemOverride = source["hasSystemOverride"];
	        this.description = source["description"];
	        this.presets = source["presets"];
	    }
	}
	export class GoSettingsSnapshot {
	    dependencySatisfied: boolean;
	    dependencyMessage?: string;
	    engineEnabled: boolean;
	    activeVersion?: runtime.VersionInfo;
	    goEnvPath: string;
	    curated: GoEnvEntry[];
	    entries: GoEnvEntry[];

	    static createFrom(source: any = {}) {
	        return new GoSettingsSnapshot(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dependencySatisfied = source["dependencySatisfied"];
	        this.dependencyMessage = source["dependencyMessage"];
	        this.engineEnabled = source["engineEnabled"];
	        this.activeVersion = this.convertValues(source["activeVersion"], runtime.VersionInfo);
	        this.goEnvPath = source["goEnvPath"];
	        this.curated = this.convertValues(source["curated"], GoEnvEntry);
	        this.entries = this.convertValues(source["entries"], GoEnvEntry);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GoToolInfo {
	    name: string;
	    binaryName: string;
	    path: string;
	    packagePath: string;
	    modulePath: string;
	    version: string;
	    goVersion: string;
	    latestVersion?: string;
	    isOutdated: boolean;
	    updateCheckError?: string;
	    isGoBinary: boolean;
	    isLocalBuild: boolean;
	    isStaleToolchain: boolean;
	    canUpdate: boolean;
	    canRebuild: boolean;
	    sizeBytes: number;
	    modTime: string;

	    static createFrom(source: any = {}) {
	        return new GoToolInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.binaryName = source["binaryName"];
	        this.path = source["path"];
	        this.packagePath = source["packagePath"];
	        this.modulePath = source["modulePath"];
	        this.version = source["version"];
	        this.goVersion = source["goVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.isOutdated = source["isOutdated"];
	        this.updateCheckError = source["updateCheckError"];
	        this.isGoBinary = source["isGoBinary"];
	        this.isLocalBuild = source["isLocalBuild"];
	        this.isStaleToolchain = source["isStaleToolchain"];
	        this.canUpdate = source["canUpdate"];
	        this.canRebuild = source["canRebuild"];
	        this.sizeBytes = source["sizeBytes"];
	        this.modTime = source["modTime"];
	    }
	}
	export class GoToolOpFailure {
	    name: string;
	    error: string;

	    static createFrom(source: any = {}) {
	        return new GoToolOpFailure(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.error = source["error"];
	    }
	}
	export class GoToolsSnapshot {
	    dependencySatisfied: boolean;
	    dependencyMessage?: string;
	    engineEnabled: boolean;
	    activeVersion?: runtime.VersionInfo;
	    goBinDir: string;
	    isBinInPath: boolean;
	    toolsCount: number;
	    staleCount: number;
	    outdatedCount: number;
	    checkedAt?: string;
	    tools: GoToolInfo[];

	    static createFrom(source: any = {}) {
	        return new GoToolsSnapshot(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dependencySatisfied = source["dependencySatisfied"];
	        this.dependencyMessage = source["dependencyMessage"];
	        this.engineEnabled = source["engineEnabled"];
	        this.activeVersion = this.convertValues(source["activeVersion"], runtime.VersionInfo);
	        this.goBinDir = source["goBinDir"];
	        this.isBinInPath = source["isBinInPath"];
	        this.toolsCount = source["toolsCount"];
	        this.staleCount = source["staleCount"];
	        this.outdatedCount = source["outdatedCount"];
	        this.checkedAt = source["checkedAt"];
	        this.tools = this.convertValues(source["tools"], GoToolInfo);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GoToolsOperationResult {
	    success: boolean;
	    action: string;
	    output: string;
	    error?: string;
	    succeeded: string[];
	    failed: GoToolOpFailure[];
	    skipped: string[];
	    snapshot?: GoToolsSnapshot;

	    static createFrom(source: any = {}) {
	        return new GoToolsOperationResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.action = source["action"];
	        this.output = source["output"];
	        this.error = source["error"];
	        this.succeeded = source["succeeded"];
	        this.failed = this.convertValues(source["failed"], GoToolOpFailure);
	        this.skipped = source["skipped"];
	        this.snapshot = this.convertValues(source["snapshot"], GoToolsSnapshot);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace php {

	export class ExtensionInfo {
	    id: string;
	    name: string;
	    dll: string;
	    category: string;
	    description: string;
	    isZend: boolean;
	    enabled: boolean;

	    static createFrom(source: any = {}) {
	        return new ExtensionInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.dll = source["dll"];
	        this.category = source["category"];
	        this.description = source["description"];
	        this.isZend = source["isZend"];
	        this.enabled = source["enabled"];
	    }
	}

}

export namespace pkgman {

	export class CorepackManagedManager {
	    id: string;
	    version: string;
	    provisioned: boolean;
	    available: boolean;
	    source: string;
	    reason?: string;

	    static createFrom(source: any = {}) {
	        return new CorepackManagedManager(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.version = source["version"];
	        this.provisioned = source["provisioned"];
	        this.available = source["available"];
	        this.source = source["source"];
	        this.reason = source["reason"];
	    }
	}
	export class CorepackStatus {
	    available: boolean;
	    version: string;
	    source: string;
	    corepackHome: string;
	    shimsDir: string;
	    isShimsInPath: boolean;
	    enabled: boolean;
	    managedManagers: CorepackManagedManager[];
	    lastAction?: string;
	    conflictMessage?: string;
	    notes: string[];

	    static createFrom(source: any = {}) {
	        return new CorepackStatus(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.version = source["version"];
	        this.source = source["source"];
	        this.corepackHome = source["corepackHome"];
	        this.shimsDir = source["shimsDir"];
	        this.isShimsInPath = source["isShimsInPath"];
	        this.enabled = source["enabled"];
	        this.managedManagers = this.convertValues(source["managedManagers"], CorepackManagedManager);
	        this.lastAction = source["lastAction"];
	        this.conflictMessage = source["conflictMessage"];
	        this.notes = source["notes"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GlobalPackage {
	    name: string;
	    version: string;
	    latest?: string;
	    description?: string;
	    homepage?: string;
	    license?: string;
	    binaries: string[];
	    enginesNode?: string;
	    engineCompatible: boolean;
	    isOutdated: boolean;
	    isPreset: boolean;
	    reserved: boolean;
	    removable: boolean;
	    path?: string;

	    static createFrom(source: any = {}) {
	        return new GlobalPackage(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.latest = source["latest"];
	        this.description = source["description"];
	        this.homepage = source["homepage"];
	        this.license = source["license"];
	        this.binaries = source["binaries"];
	        this.enginesNode = source["enginesNode"];
	        this.engineCompatible = source["engineCompatible"];
	        this.isOutdated = source["isOutdated"];
	        this.isPreset = source["isPreset"];
	        this.reserved = source["reserved"];
	        this.removable = source["removable"];
	        this.path = source["path"];
	    }
	}
	export class PackageManagerCapabilities {
	    bundledWithNode: boolean;
	    globalPackages: boolean;
	    projectLocalOnly: boolean;
	    settingsMode: string;
	    cacheKind: string;
	    versionProvisioning: string;
	    managesNode: boolean;
	    outdatedCheck: boolean;
	    cacheClean: boolean;
	    cacheVerify: boolean;
	    cachePrune: boolean;
	    cacheStatus: boolean;

	    static createFrom(source: any = {}) {
	        return new PackageManagerCapabilities(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bundledWithNode = source["bundledWithNode"];
	        this.globalPackages = source["globalPackages"];
	        this.projectLocalOnly = source["projectLocalOnly"];
	        this.settingsMode = source["settingsMode"];
	        this.cacheKind = source["cacheKind"];
	        this.versionProvisioning = source["versionProvisioning"];
	        this.managesNode = source["managesNode"];
	        this.outdatedCheck = source["outdatedCheck"];
	        this.cacheClean = source["cacheClean"];
	        this.cacheVerify = source["cacheVerify"];
	        this.cachePrune = source["cachePrune"];
	        this.cacheStatus = source["cacheStatus"];
	    }
	}
	export class PackageManagerCleanupOptions {
	    managerId: string;
	    keepPath: boolean;
	    cleanCache: boolean;
	    purgePackages: boolean;
	    keepCorepackShims: boolean;

	    static createFrom(source: any = {}) {
	        return new PackageManagerCleanupOptions(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.managerId = source["managerId"];
	        this.keepPath = source["keepPath"];
	        this.cleanCache = source["cleanCache"];
	        this.purgePackages = source["purgePackages"];
	        this.keepCorepackShims = source["keepCorepackShims"];
	    }
	}
	export class PackageManagerSkip {
	    name: string;
	    code: string;
	    detail?: string;

	    static createFrom(source: any = {}) {
	        return new PackageManagerSkip(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.code = source["code"];
	        this.detail = source["detail"];
	    }
	}
	export class PackageManagerCleanupResult {
	    managerId: string;
	    success: boolean;
	    pathRemoved: boolean;
	    stalePathRemoved: boolean;
	    preservedPathEntries: string[];
	    cacheCleaned: boolean;
	    packagesPurged: boolean;
	    corepackShimsRemoved: boolean;
	    skipped: PackageManagerSkip[];
	    deletedPaths: string[];
	    message: string;

	    static createFrom(source: any = {}) {
	        return new PackageManagerCleanupResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.managerId = source["managerId"];
	        this.success = source["success"];
	        this.pathRemoved = source["pathRemoved"];
	        this.stalePathRemoved = source["stalePathRemoved"];
	        this.preservedPathEntries = source["preservedPathEntries"];
	        this.cacheCleaned = source["cacheCleaned"];
	        this.packagesPurged = source["packagesPurged"];
	        this.corepackShimsRemoved = source["corepackShimsRemoved"];
	        this.skipped = this.convertValues(source["skipped"], PackageManagerSkip);
	        this.deletedPaths = source["deletedPaths"];
	        this.message = source["message"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PackageManagerDriftInfo {
	    managerId: string;
	    hasDrift: boolean;
	    dismissed: boolean;
	    lastNodeAbi: string;
	    currentNodeAbi: string;
	    lastNodeVersion: string;
	    currentNodeVersion: string;
	    affectedPackages: number;
	    message: string;

	    static createFrom(source: any = {}) {
	        return new PackageManagerDriftInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.managerId = source["managerId"];
	        this.hasDrift = source["hasDrift"];
	        this.dismissed = source["dismissed"];
	        this.lastNodeAbi = source["lastNodeAbi"];
	        this.currentNodeAbi = source["currentNodeAbi"];
	        this.lastNodeVersion = source["lastNodeVersion"];
	        this.currentNodeVersion = source["currentNodeVersion"];
	        this.affectedPackages = source["affectedPackages"];
	        this.message = source["message"];
	    }
	}
	export class PackageManagerOpFailure {
	    name: string;
	    error: string;

	    static createFrom(source: any = {}) {
	        return new PackageManagerOpFailure(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.error = source["error"];
	    }
	}
	export class PackageManagerStatus {
	    id: string;
	    displayName: string;
	    variant: string;
	    available: boolean;
	    version: string;
	    source: string;
	    executablePath: string;
	    shadowedPaths: string[];
	    conflictMessage?: string;
	    capabilities: PackageManagerCapabilities;
	    prefix?: string;
	    prefixSource?: string;
	    home?: string;
	    configPaths: string[];
	    globalBinDir: string;
	    isGlobalBinInPath: boolean;
	    globalBinPathState: string;
	    cacheDir: string;
	    packagesCount: number;
	    outdatedCount: number;
	    outdatedError?: string;
	    drift?: PackageManagerDriftInfo;
	    notes: string[];

	    static createFrom(source: any = {}) {
	        return new PackageManagerStatus(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.displayName = source["displayName"];
	        this.variant = source["variant"];
	        this.available = source["available"];
	        this.version = source["version"];
	        this.source = source["source"];
	        this.executablePath = source["executablePath"];
	        this.shadowedPaths = source["shadowedPaths"];
	        this.conflictMessage = source["conflictMessage"];
	        this.capabilities = this.convertValues(source["capabilities"], PackageManagerCapabilities);
	        this.prefix = source["prefix"];
	        this.prefixSource = source["prefixSource"];
	        this.home = source["home"];
	        this.configPaths = source["configPaths"];
	        this.globalBinDir = source["globalBinDir"];
	        this.isGlobalBinInPath = source["isGlobalBinInPath"];
	        this.globalBinPathState = source["globalBinPathState"];
	        this.cacheDir = source["cacheDir"];
	        this.packagesCount = source["packagesCount"];
	        this.outdatedCount = source["outdatedCount"];
	        this.outdatedError = source["outdatedError"];
	        this.drift = this.convertValues(source["drift"], PackageManagerDriftInfo);
	        this.notes = source["notes"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PackageManagerOperationResult {
	    managerId: string;
	    action: string;
	    success: boolean;
	    output: string;
	    error?: string;
	    succeeded: string[];
	    failed: PackageManagerOpFailure[];
	    skipped: PackageManagerSkip[];
	    snapshot?: PackageManagerStatus;
	    notes: string[];

	    static createFrom(source: any = {}) {
	        return new PackageManagerOperationResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.managerId = source["managerId"];
	        this.action = source["action"];
	        this.success = source["success"];
	        this.output = source["output"];
	        this.error = source["error"];
	        this.succeeded = source["succeeded"];
	        this.failed = this.convertValues(source["failed"], PackageManagerOpFailure);
	        this.skipped = this.convertValues(source["skipped"], PackageManagerSkip);
	        this.snapshot = this.convertValues(source["snapshot"], PackageManagerStatus);
	        this.notes = source["notes"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PackageManagerSettingEntry {
	    key: string;
	    value: string;
	    maskedValue?: string;
	    scope: string;
	    isCurated: boolean;
	    readOnly: boolean;
	    isSecret: boolean;
	    hasOverride: boolean;
	    overrideScope?: string;
	    overrideValue?: string;
	    description?: string;
	    presets: string[];

	    static createFrom(source: any = {}) {
	        return new PackageManagerSettingEntry(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.maskedValue = source["maskedValue"];
	        this.scope = source["scope"];
	        this.isCurated = source["isCurated"];
	        this.readOnly = source["readOnly"];
	        this.isSecret = source["isSecret"];
	        this.hasOverride = source["hasOverride"];
	        this.overrideScope = source["overrideScope"];
	        this.overrideValue = source["overrideValue"];
	        this.description = source["description"];
	        this.presets = source["presets"];
	    }
	}
	export class PackageManagerSettingsSnapshot {
	    dependencySatisfied: boolean;
	    dependencyMessage: string;
	    managerId: string;
	    variant: string;
	    settingsMode: string;
	    configPaths: string[];
	    curated: PackageManagerSettingEntry[];
	    entries: PackageManagerSettingEntry[];
	    hasSecrets: boolean;
	    notes: string[];

	    static createFrom(source: any = {}) {
	        return new PackageManagerSettingsSnapshot(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dependencySatisfied = source["dependencySatisfied"];
	        this.dependencyMessage = source["dependencyMessage"];
	        this.managerId = source["managerId"];
	        this.variant = source["variant"];
	        this.settingsMode = source["settingsMode"];
	        this.configPaths = source["configPaths"];
	        this.curated = this.convertValues(source["curated"], PackageManagerSettingEntry);
	        this.entries = this.convertValues(source["entries"], PackageManagerSettingEntry);
	        this.hasSecrets = source["hasSecrets"];
	        this.notes = source["notes"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}


	export class PackageManagerToolStatus {
	    dependencySatisfied: boolean;
	    dependencyMessage: string;
	    nodeVersion: string;
	    nodeAbi: string;
	    nodeEnabled: boolean;
	    nodeCurrentLink: string;
	    managers: PackageManagerStatus[];
	    corepack: CorepackStatus;
	    conflicts: string[];
	    stalePathEntries: string[];

	    static createFrom(source: any = {}) {
	        return new PackageManagerToolStatus(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dependencySatisfied = source["dependencySatisfied"];
	        this.dependencyMessage = source["dependencyMessage"];
	        this.nodeVersion = source["nodeVersion"];
	        this.nodeAbi = source["nodeAbi"];
	        this.nodeEnabled = source["nodeEnabled"];
	        this.nodeCurrentLink = source["nodeCurrentLink"];
	        this.managers = this.convertValues(source["managers"], PackageManagerStatus);
	        this.corepack = this.convertValues(source["corepack"], CorepackStatus);
	        this.conflicts = source["conflicts"];
	        this.stalePathEntries = source["stalePathEntries"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace platform {

	export class MigrationStatus {
	    status: string;
	    migratedFromLegacy: boolean;
	    lockedPath: string;
	    message: string;

	    static createFrom(source: any = {}) {
	        return new MigrationStatus(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.migratedFromLegacy = source["migratedFromLegacy"];
	        this.lockedPath = source["lockedPath"];
	        this.message = source["message"];
	    }
	}
	export class WindowsVersionInfo {
	    isWindows: boolean;
	    isSupported: boolean;
	    major: number;
	    minor: number;
	    build: number;
	    kernel: string;
	    osName: string;
	    errorMessage: string;

	    static createFrom(source: any = {}) {
	        return new WindowsVersionInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.isWindows = source["isWindows"];
	        this.isSupported = source["isSupported"];
	        this.major = source["major"];
	        this.minor = source["minor"];
	        this.build = source["build"];
	        this.kernel = source["kernel"];
	        this.osName = source["osName"];
	        this.errorMessage = source["errorMessage"];
	    }
	}

}

export namespace runtime {

	export class CleanupResult {
	    baseDirDeleted: boolean;
	    pathRemoved: boolean;
	    junctionRemoved: boolean;
	    envVarsRemoved: boolean;
	    warnings: string[];

	    static createFrom(source: any = {}) {
	        return new CleanupResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.baseDirDeleted = source["baseDirDeleted"];
	        this.pathRemoved = source["pathRemoved"];
	        this.junctionRemoved = source["junctionRemoved"];
	        this.envVarsRemoved = source["envVarsRemoved"];
	        this.warnings = source["warnings"];
	    }
	}
	export class EnvVarEntry {
	    name: string;
	    value: string;
	    isConfigured: boolean;

	    static createFrom(source: any = {}) {
	        return new EnvVarEntry(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	        this.isConfigured = source["isConfigured"];
	    }
	}
	export class PathStatus {
	    currentLink: string;
	    pathEntry: string;
	    isInUserPath: boolean;
	    activeLocations: string[];
	    isPrimary: boolean;
	    envVars: EnvVarEntry[];

	    static createFrom(source: any = {}) {
	        return new PathStatus(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentLink = source["currentLink"];
	        this.pathEntry = source["pathEntry"];
	        this.isInUserPath = source["isInUserPath"];
	        this.activeLocations = source["activeLocations"];
	        this.isPrimary = source["isPrimary"];
	        this.envVars = this.convertValues(source["envVars"], EnvVarEntry);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VersionInfo {
	    id: string;
	    engineId: string;
	    path: string;
	    version: string;
	    type: string;
	    arch: string;
	    isActive: boolean;
	    executablePath: string;
	    configPath: string;
	    meta?: Record<string, string>;

	    static createFrom(source: any = {}) {
	        return new VersionInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.engineId = source["engineId"];
	        this.path = source["path"];
	        this.version = source["version"];
	        this.type = source["type"];
	        this.arch = source["arch"];
	        this.isActive = source["isActive"];
	        this.executablePath = source["executablePath"];
	        this.configPath = source["configPath"];
	        this.meta = source["meta"];
	    }
	}
	export class EngineSummary {
	    id: string;
	    displayName: string;
	    category: string;
	    enabled: boolean;
	    capabilities: string[];
	    current?: VersionInfo;
	    installedCount: number;
	    pathStatus: PathStatus;

	    static createFrom(source: any = {}) {
	        return new EngineSummary(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.displayName = source["displayName"];
	        this.category = source["category"];
	        this.enabled = source["enabled"];
	        this.capabilities = source["capabilities"];
	        this.current = this.convertValues(source["current"], VersionInfo);
	        this.installedCount = source["installedCount"];
	        this.pathStatus = this.convertValues(source["pathStatus"], PathStatus);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EngineState {
	    summary: EngineSummary;
	    installed: VersionInfo[];
	    currentLink: string;

	    static createFrom(source: any = {}) {
	        return new EngineState(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = this.convertValues(source["summary"], EngineSummary);
	        this.installed = this.convertValues(source["installed"], VersionInfo);
	        this.currentLink = source["currentLink"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}


	export class ReleaseInfo {
	    id: string;
	    branch: string;
	    version: string;
	    type: string;
	    compiler: string;
	    arch: string;
	    zipName: string;
	    url: string;
	    archiveUrl: string;
	    sha256: string;
	    size: string;
	    meta?: Record<string, string>;

	    static createFrom(source: any = {}) {
	        return new ReleaseInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.branch = source["branch"];
	        this.version = source["version"];
	        this.type = source["type"];
	        this.compiler = source["compiler"];
	        this.arch = source["arch"];
	        this.zipName = source["zipName"];
	        this.url = source["url"];
	        this.archiveUrl = source["archiveUrl"];
	        this.sha256 = source["sha256"];
	        this.size = source["size"];
	        this.meta = source["meta"];
	    }
	}
	export class InstallResult {
	    targetDir: string;
	    alreadyInstalled: boolean;
	    release?: ReleaseInfo;

	    static createFrom(source: any = {}) {
	        return new InstallResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.targetDir = source["targetDir"];
	        this.alreadyInstalled = source["alreadyInstalled"];
	        this.release = this.convertValues(source["release"], ReleaseInfo);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}


	export class SwitchResult {
	    success: boolean;
	    target?: VersionInfo;
	    current?: VersionInfo;
	    pathStatus: PathStatus;

	    static createFrom(source: any = {}) {
	        return new SwitchResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.target = this.convertValues(source["target"], VersionInfo);
	        this.current = this.convertValues(source["current"], VersionInfo);
	        this.pathStatus = this.convertValues(source["pathStatus"], PathStatus);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ToolSummary {
	    id: string;
	    displayName: string;
	    installed: boolean;
	    version: string;
	    enabled: boolean;
	    dependsOnEngine: string;
	    dependencySatisfied: boolean;
	    dependencyMessage: string;

	    static createFrom(source: any = {}) {
	        return new ToolSummary(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.displayName = source["displayName"];
	        this.installed = source["installed"];
	        this.version = source["version"];
	        this.enabled = source["enabled"];
	        this.dependsOnEngine = source["dependsOnEngine"];
	        this.dependencySatisfied = source["dependencySatisfied"];
	        this.dependencyMessage = source["dependencyMessage"];
	    }
	}
	export class UninstallResult {
	    success: boolean;
	    target?: VersionInfo;
	    wasActive: boolean;
	    switchedTo?: VersionInfo;
	    deletedCacheFiles: string[];

	    static createFrom(source: any = {}) {
	        return new UninstallResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.target = this.convertValues(source["target"], VersionInfo);
	        this.wasActive = source["wasActive"];
	        this.switchedTo = this.convertValues(source["switchedTo"], VersionInfo);
	        this.deletedCacheFiles = source["deletedCacheFiles"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UpdateItem {
	    installedId: string;
	    currentVersion: string;
	    latestVersion: string;
	    type: string;
	    arch: string;
	    isActive: boolean;
	    release?: ReleaseInfo;
	    hasUpdate: boolean;

	    static createFrom(source: any = {}) {
	        return new UpdateItem(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.installedId = source["installedId"];
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.type = source["type"];
	        this.arch = source["arch"];
	        this.isActive = source["isActive"];
	        this.release = this.convertValues(source["release"], ReleaseInfo);
	        this.hasUpdate = source["hasUpdate"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UpdateResult {
	    updated: boolean;
	    oldVersion: string;
	    newVersion: string;
	    switched: boolean;
	    message: string;
	    currentVersion: string;
	    targetDir: string;
	    release?: ReleaseInfo;

	    static createFrom(source: any = {}) {
	        return new UpdateResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.updated = source["updated"];
	        this.oldVersion = source["oldVersion"];
	        this.newVersion = source["newVersion"];
	        this.switched = source["switched"];
	        this.message = source["message"];
	        this.currentVersion = source["currentVersion"];
	        this.targetDir = source["targetDir"];
	        this.release = this.convertValues(source["release"], ReleaseInfo);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

	export class WorkspaceHealth {
	    totalEngines: number;
	    enabledEngines: number;
	    activeEngines: number;
	    totalTools: number;
	    installedTools: number;
	    pathWarnings: number;
	    migrationBlocked: boolean;

	    static createFrom(source: any = {}) {
	        return new WorkspaceHealth(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalEngines = source["totalEngines"];
	        this.enabledEngines = source["enabledEngines"];
	        this.activeEngines = source["activeEngines"];
	        this.totalTools = source["totalTools"];
	        this.installedTools = source["installedTools"];
	        this.pathWarnings = source["pathWarnings"];
	        this.migrationBlocked = source["migrationBlocked"];
	    }
	}
	export class WorkspaceState {
	    osInfo: platform.WindowsVersionInfo;
	    migrationStatus: platform.MigrationStatus;
	    health: WorkspaceHealth;
	    engines: EngineSummary[];
	    tools: ToolSummary[];
	    baseDir: string;

	    static createFrom(source: any = {}) {
	        return new WorkspaceState(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.osInfo = this.convertValues(source["osInfo"], platform.WindowsVersionInfo);
	        this.migrationStatus = this.convertValues(source["migrationStatus"], platform.MigrationStatus);
	        this.health = this.convertValues(source["health"], WorkspaceHealth);
	        this.engines = this.convertValues(source["engines"], EngineSummary);
	        this.tools = this.convertValues(source["tools"], ToolSummary);
	        this.baseDir = source["baseDir"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}
