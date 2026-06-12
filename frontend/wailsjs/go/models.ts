export namespace main {
	
	export class Config {
	    inputDir: string;
	    outputDir: string;
	    mode: string;
	    tolerance: number;
	    targetWidth: number;
	    targetHeight: number;
	    keepAspect: boolean;
	    colorLevels: number;
	    pixelScale: number;
	    outline: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inputDir = source["inputDir"];
	        this.outputDir = source["outputDir"];
	        this.mode = source["mode"];
	        this.tolerance = source["tolerance"];
	        this.targetWidth = source["targetWidth"];
	        this.targetHeight = source["targetHeight"];
	        this.keepAspect = source["keepAspect"];
	        this.colorLevels = source["colorLevels"];
	        this.pixelScale = source["pixelScale"];
	        this.outline = source["outline"];
	    }
	}
	export class ProcessResult {
	    fileName: string;
	    success: boolean;
	    error?: string;
	    outputPath?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProcessResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.success = source["success"];
	        this.error = source["error"];
	        this.outputPath = source["outputPath"];
	    }
	}

}

