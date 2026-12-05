export namespace main {

	export class CompileResult {
	    pdfBase64: string;
	    log: string;
	    error: string;
	    pages: number;

	    static createFrom(source: any = {}) {
	        return new CompileResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pdfBase64 = source["pdfBase64"];
	        this.log = source["log"];
	        this.error = source["error"];
	        this.pages = source["pages"];
	    }
	}

}
