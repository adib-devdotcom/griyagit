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

}

