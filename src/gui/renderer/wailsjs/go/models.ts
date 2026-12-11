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

	    static createFrom(source: any = {}) {
	        return new CleanupResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.baseDirDeleted = source["baseDirDeleted"];
	        this.pathRemoved = source["pathRemoved"];
	        this.junctionRemoved = source["junctionRemoved"];
	        this.envVarsRemoved = source["envVarsRemoved"];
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
