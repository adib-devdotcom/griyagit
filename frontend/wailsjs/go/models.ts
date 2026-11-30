export namespace backup {
	
	export class HistoryEntry {
	    time: string;
	    path: string;
	    name: string;
	    source: string;
	    ok: boolean;
	    skipped: boolean;
	    conflict: boolean;
	    conflictBranch?: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.path = source["path"];
	        this.name = source["name"];
	        this.source = source["source"];
	        this.ok = source["ok"];
	        this.skipped = source["skipped"];
	        this.conflict = source["conflict"];
	        this.conflictBranch = source["conflictBranch"];
	        this.message = source["message"];
	    }
	}
	export class HistoryPage {
	    entries: HistoryEntry[];
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entries = this.convertValues(source["entries"], HistoryEntry);
	        this.total = source["total"];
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

export namespace config {
	
	export class BackupConfig {
	    enabled: boolean;
	    scheduleType: string;
	    intervalHours: number;
	    fixedTime: string;
	    commitTemplate: string;
	    stageAll: boolean;
	    skipIfClean: boolean;
	    remote: string;
	    branchMode: string;
	    fixedBranch: string;
	    conflictPrefix: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.scheduleType = source["scheduleType"];
	        this.intervalHours = source["intervalHours"];
	        this.fixedTime = source["fixedTime"];
	        this.commitTemplate = source["commitTemplate"];
	        this.stageAll = source["stageAll"];
	        this.skipIfClean = source["skipIfClean"];
	        this.remote = source["remote"];
	        this.branchMode = source["branchMode"];
	        this.fixedBranch = source["fixedBranch"];
	        this.conflictPrefix = source["conflictPrefix"];
	    }
	}
	export class NewRepoDefaults {
	    provider: string;
	    owner: string;
	    public: boolean;
	    protocol: string;
	    branch: string;
	    commitMessage: string;
	    addGitignore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NewRepoDefaults(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.owner = source["owner"];
	        this.public = source["public"];
	        this.protocol = source["protocol"];
	        this.branch = source["branch"];
	        this.commitMessage = source["commitMessage"];
	        this.addGitignore = source["addGitignore"];
	    }
	}
	export class RepoConfig {
	    path: string;
	    backup: BackupConfig;
	
	    static createFrom(source: any = {}) {
	        return new RepoConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.backup = this.convertValues(source["backup"], BackupConfig);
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
	export class Config {
	    scanPaths: string[];
	    defaults: BackupConfig;
	    repos: Record<string, RepoConfig>;
	    notifySuccess: boolean;
	    notifyFailure: boolean;
	    newRepo?: NewRepoDefaults;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scanPaths = source["scanPaths"];
	        this.defaults = this.convertValues(source["defaults"], BackupConfig);
	        this.repos = this.convertValues(source["repos"], RepoConfig, true);
	        this.notifySuccess = source["notifySuccess"];
	        this.notifyFailure = source["notifyFailure"];
	        this.newRepo = this.convertValues(source["newRepo"], NewRepoDefaults);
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

export namespace git {
	
	export class BranchInfo {
	    name: string;
	    isCurrent: boolean;
	    isRemote: boolean;
	    upstream?: string;
	    track?: string;
	    hash: string;
	    subject: string;
	    date: string;
	
	    static createFrom(source: any = {}) {
	        return new BranchInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.isCurrent = source["isCurrent"];
	        this.isRemote = source["isRemote"];
	        this.upstream = source["upstream"];
	        this.track = source["track"];
	        this.hash = source["hash"];
	        this.subject = source["subject"];
	        this.date = source["date"];
	    }
	}
	export class ChangedFile {
	    path: string;
	    origPath?: string;
	    status: string;
	    staged: boolean;
	    unstaged: boolean;
	    untracked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChangedFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.origPath = source["origPath"];
	        this.status = source["status"];
	        this.staged = source["staged"];
	        this.unstaged = source["unstaged"];
	        this.untracked = source["untracked"];
	    }
	}
	export class ChangedFiles {
	    files: ChangedFile[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChangedFiles(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = this.convertValues(source["files"], ChangedFile);
	        this.truncated = source["truncated"];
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
	export class CommitInfo {
	    hash: string;
	    msg: string;
	    author: string;
	    date: string;
	
	    static createFrom(source: any = {}) {
	        return new CommitInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.msg = source["msg"];
	        this.author = source["author"];
	        this.date = source["date"];
	    }
	}
	export class CommitPage {
	    commits: CommitInfo[];
	    hasMore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CommitPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.commits = this.convertValues(source["commits"], CommitInfo);
	        this.hasMore = source["hasMore"];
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
	export class FileDiff {
	    path: string;
	    staged: boolean;
	    text: string;
	    truncated: boolean;
	    binary: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileDiff(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.staged = source["staged"];
	        this.text = source["text"];
	        this.truncated = source["truncated"];
	        this.binary = source["binary"];
	    }
	}
	export class RiskItem {
	    path: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new RiskItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.reason = source["reason"];
	    }
	}
	export class Status {
	    path: string;
	    name: string;
	    branch: string;
	    dirty: boolean;
	    modified: number;
	    staged: number;
	    untracked: number;
	    ahead: number;
	    behind: number;
	    lastCommit: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.branch = source["branch"];
	        this.dirty = source["dirty"];
	        this.modified = source["modified"];
	        this.staged = source["staged"];
	        this.untracked = source["untracked"];
	        this.ahead = source["ahead"];
	        this.behind = source["behind"];
	        this.lastCommit = source["lastCommit"];
	        this.error = source["error"];
	    }
	}
	export class UntrackedPreview {
	    files: number;
	    risky: RiskItem[];
	    riskyTotal: number;
	    hasGitignore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UntrackedPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = source["files"];
	        this.risky = this.convertValues(source["risky"], RiskItem);
	        this.riskyTotal = source["riskyTotal"];
	        this.hasGitignore = source["hasGitignore"];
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

export namespace github {
	
	export class Owners {
	    login: string;
	    orgs: string[];
	    orgsError?: string;
	
	    static createFrom(source: any = {}) {
	        return new Owners(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.login = source["login"];
	        this.orgs = source["orgs"];
	        this.orgsError = source["orgsError"];
	    }
	}

}

export namespace main {
	
	export class BackupResult {
	    ok: boolean;
	    skipped: boolean;
	    conflict: boolean;
	    conflictBranch?: string;
	    message: string;
	    timestamp: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.skipped = source["skipped"];
	        this.conflict = source["conflict"];
	        this.conflictBranch = source["conflictBranch"];
	        this.message = source["message"];
	        this.timestamp = source["timestamp"];
	    }
	}
	export class BuildInfo {
	    version: string;
	    buildTime: string;
	    commit: string;
	    channel: string;
	    showBadge: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BuildInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.buildTime = source["buildTime"];
	        this.commit = source["commit"];
	        this.channel = source["channel"];
	        this.showBadge = source["showBadge"];
	    }
	}
	export class CreateRepoRequest {
	    path: string;
	    provider: string;
	    remoteUrl: string;
	    owner: string;
	    name: string;
	    description: string;
	    private: boolean;
	    protocol: string;
	    branch: string;
	    commitMessage: string;
	    addGitignore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CreateRepoRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.provider = source["provider"];
	        this.remoteUrl = source["remoteUrl"];
	        this.owner = source["owner"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.private = source["private"];
	        this.protocol = source["protocol"];
	        this.branch = source["branch"];
	        this.commitMessage = source["commitMessage"];
	        this.addGitignore = source["addGitignore"];
	    }
	}
	export class CreateRepoResult {
	    path: string;
	    webUrl: string;
	    remote: string;
	    pushed: boolean;
	    warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateRepoResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.webUrl = source["webUrl"];
	        this.remote = source["remote"];
	        this.pushed = source["pushed"];
	        this.warning = source["warning"];
	    }
	}
	export class NextRunResult {
	    next: string;
	    last: string;
	    due: boolean;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NextRunResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.next = source["next"];
	        this.last = source["last"];
	        this.due = source["due"];
	        this.enabled = source["enabled"];
	    }
	}
	export class ScanResult {
	    repos: git.Status[];
	    folders: string[];
	
	    static createFrom(source: any = {}) {
	        return new ScanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repos = this.convertValues(source["repos"], git.Status);
	        this.folders = source["folders"];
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

