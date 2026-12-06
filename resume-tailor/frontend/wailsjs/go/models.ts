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
	export class EditableUnit {
	    id: string;
	    text: string;

	    static createFrom(source: any = {}) {
	        return new EditableUnit(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	    }
	}
	export class MatchSuggestion {
	    id: string;
	    title: string;
	    rationale: string;
	    originalText: string;
	    text: string;

	    static createFrom(source: any = {}) {
	        return new MatchSuggestion(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.rationale = source["rationale"];
	        this.originalText = source["originalText"];
	        this.text = source["text"];
	    }
	}
	export class JDMatchResult {
	    companyName: string;
	    role: string;
	    score: number;
	    summary: string;
	    strengths: string[];
	    gaps: string[];
	    suggestions: MatchSuggestion[];
	    error: string;

	    static createFrom(source: any = {}) {
	        return new JDMatchResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.companyName = source["companyName"];
	        this.role = source["role"];
	        this.score = source["score"];
	        this.summary = source["summary"];
	        this.strengths = source["strengths"];
	        this.gaps = source["gaps"];
	        this.suggestions = this.convertValues(source["suggestions"], MatchSuggestion);
	        this.error = source["error"];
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

	export class Settings {
	    provider: string;
	    baseUrl: string;
	    model: string;
	    defaultResumeName: string;
	    includeTimestamp: boolean;
	    apiKeyConfigured: boolean;
	    codexLoggedIn: boolean;

	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.baseUrl = source["baseUrl"];
	        this.model = source["model"];
	        this.defaultResumeName = source["defaultResumeName"];
	        this.includeTimestamp = source["includeTimestamp"];
	        this.apiKeyConfigured = source["apiKeyConfigured"];
	        this.codexLoggedIn = source["codexLoggedIn"];
	    }
	}
	export class UnitEdit {
	    id: string;
	    originalText: string;
	    text: string;

	    static createFrom(source: any = {}) {
	        return new UnitEdit(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.originalText = source["originalText"];
	        this.text = source["text"];
	    }
	}
	export class TailorResult {
	    edits: UnitEdit[];
	    tex: string;
	    error: string;

	    static createFrom(source: any = {}) {
	        return new TailorResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.edits = this.convertValues(source["edits"], UnitEdit);
	        this.tex = source["tex"];
	        this.error = source["error"];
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

