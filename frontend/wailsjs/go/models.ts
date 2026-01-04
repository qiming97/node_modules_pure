export namespace main {
	
	export class DeleteResult {
	    success: boolean;
	    message: string;
	    deletedCount: number;
	    freedSize: number;
	    freedSizeStr: string;
	
	    static createFrom(source: any = {}) {
	        return new DeleteResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.deletedCount = source["deletedCount"];
	        this.freedSize = source["freedSize"];
	        this.freedSizeStr = source["freedSizeStr"];
	    }
	}
	export class NodeProject {
	    name: string;
	    folderName: string;
	    path: string;
	    nodeModulesPath: string;
	    lastModified: number;
	    lastModifiedStr: string;
	    daysAgo: number;
	    size: number;
	    sizeStr: string;
	
	    static createFrom(source: any = {}) {
	        return new NodeProject(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.folderName = source["folderName"];
	        this.path = source["path"];
	        this.nodeModulesPath = source["nodeModulesPath"];
	        this.lastModified = source["lastModified"];
	        this.lastModifiedStr = source["lastModifiedStr"];
	        this.daysAgo = source["daysAgo"];
	        this.size = source["size"];
	        this.sizeStr = source["sizeStr"];
	    }
	}
	export class ScanResult {
	    projects: NodeProject[];
	    total: number;
	    totalSize: number;
	    totalSizeStr: string;
	    cancelled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ScanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projects = this.convertValues(source["projects"], NodeProject);
	        this.total = source["total"];
	        this.totalSize = source["totalSize"];
	        this.totalSizeStr = source["totalSizeStr"];
	        this.cancelled = source["cancelled"];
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

