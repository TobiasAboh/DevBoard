export namespace llm {
	
	export class GeneratedTask {
	    title: string;
	    description: string;
	    targetFiles?: string[];
	    verificationCommand?: string;
	
	    static createFrom(source: any = {}) {
	        return new GeneratedTask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.description = source["description"];
	        this.targetFiles = source["targetFiles"];
	        this.verificationCommand = source["verificationCommand"];
	    }
	}
	export class DailyTaskPromptResponse {
	    summary: string;
	    tasks: GeneratedTask[];
	
	    static createFrom(source: any = {}) {
	        return new DailyTaskPromptResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = source["summary"];
	        this.tasks = this.convertValues(source["tasks"], GeneratedTask);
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
	export class FailureExplanationResponse {
	    failedTest: string;
	    explanation: string;
	    suspectedFiles: string[];
	    nextSteps: string[];
	
	    static createFrom(source: any = {}) {
	        return new FailureExplanationResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.failedTest = source["failedTest"];
	        this.explanation = source["explanation"];
	        this.suspectedFiles = source["suspectedFiles"];
	        this.nextSteps = source["nextSteps"];
	    }
	}
	
	export class SuggestedRule {
	    ruleType: string;
	    command: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new SuggestedRule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ruleType = source["ruleType"];
	        this.command = source["command"];
	        this.description = source["description"];
	    }
	}
	export class PlanResponse {
	    summary: string;
	    steps: string[];
	    targetFiles: string[];
	    suggestedRules: SuggestedRule[];
	
	    static createFrom(source: any = {}) {
	        return new PlanResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = source["summary"];
	        this.steps = source["steps"];
	        this.targetFiles = source["targetFiles"];
	        this.suggestedRules = this.convertValues(source["suggestedRules"], SuggestedRule);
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

export namespace project {
	
	export class Project {
	    ID: string;
	    Name: string;
	    RootPath: string;
	    // Go type: time
	    CreatedAt: any;
	    // Go type: time
	    UpdatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Project(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.RootPath = source["RootPath"];
	        this.CreatedAt = this.convertValues(source["CreatedAt"], null);
	        this.UpdatedAt = this.convertValues(source["UpdatedAt"], null);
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

export namespace runner {
	
	export class ExecutionResult {
	    ruleId?: string;
	    command: string;
	    success: boolean;
	    exitCode: number;
	    stdout: string;
	    stderr: string;
	    duration: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExecutionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ruleId = source["ruleId"];
	        this.command = source["command"];
	        this.success = source["success"];
	        this.exitCode = source["exitCode"];
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.duration = source["duration"];
	        this.error = source["error"];
	    }
	}

}

export namespace storage {
	
	export class Task {
	    id: string;
	    projectId: string;
	    title: string;
	    description: string;
	    status: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.projectId = source["projectId"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.status = source["status"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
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
	export class TaskContext {
	    id: string;
	    taskId: string;
	    filePath: string;
	    symbolName?: string;
	    relevanceReason?: string;
	    snippet?: string;
	
	    static createFrom(source: any = {}) {
	        return new TaskContext(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.taskId = source["taskId"];
	        this.filePath = source["filePath"];
	        this.symbolName = source["symbolName"];
	        this.relevanceReason = source["relevanceReason"];
	        this.snippet = source["snippet"];
	    }
	}
	export class VerificationRule {
	    id: string;
	    taskId: string;
	    ruleType: string;
	    command: string;
	    expectedOutput?: string;
	    status: string;
	    // Go type: time
	    lastRunAt?: any;
	
	    static createFrom(source: any = {}) {
	        return new VerificationRule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.taskId = source["taskId"];
	        this.ruleType = source["ruleType"];
	        this.command = source["command"];
	        this.expectedOutput = source["expectedOutput"];
	        this.status = source["status"];
	        this.lastRunAt = this.convertValues(source["lastRunAt"], null);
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

export namespace tasks {
	
	export class TaskDetail {
	    Task: storage.Task;
	    Context: storage.TaskContext[];
	    VerificationRules: storage.VerificationRule[];
	    Dependencies: string[];
	    BlockedTasks: string[];
	
	    static createFrom(source: any = {}) {
	        return new TaskDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Task = this.convertValues(source["Task"], storage.Task);
	        this.Context = this.convertValues(source["Context"], storage.TaskContext);
	        this.VerificationRules = this.convertValues(source["VerificationRules"], storage.VerificationRule);
	        this.Dependencies = source["Dependencies"];
	        this.BlockedTasks = source["BlockedTasks"];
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

export namespace updater {
	
	export class UpdateInfo {
	    currentVersion: string;
	    latestVersion: string;
	    available: boolean;
	    releaseNotes: string;
	    releaseUrl: string;
	    assetName: string;
	    assetUrl: string;
	    assetSize: number;
	    publishedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.available = source["available"];
	        this.releaseNotes = source["releaseNotes"];
	        this.releaseUrl = source["releaseUrl"];
	        this.assetName = source["assetName"];
	        this.assetUrl = source["assetUrl"];
	        this.assetSize = source["assetSize"];
	        this.publishedAt = source["publishedAt"];
	    }
	}

	export class UpdateProgress {
	    stage: string;
	    percent: number;
	    downloaded: number;
	    total: number;
	    message: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stage = source["stage"];
	        this.percent = source["percent"];
	        this.downloaded = source["downloaded"];
	        this.total = source["total"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}

}

export namespace verifier {
	
	export class TaskVerificationResult {
	    taskId: string;
	    completed: boolean;
	    ruleResults?: runner.ExecutionResult[];
	    llmFeedback?: string;
	    missingItems?: string[];
	    error?: string;
	    failureExplanation?: llm.FailureExplanationResponse;
	
	    static createFrom(source: any = {}) {
	        return new TaskVerificationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.taskId = source["taskId"];
	        this.completed = source["completed"];
	        this.ruleResults = this.convertValues(source["ruleResults"], runner.ExecutionResult);
	        this.llmFeedback = source["llmFeedback"];
	        this.missingItems = source["missingItems"];
	        this.error = source["error"];
	        this.failureExplanation = this.convertValues(source["failureExplanation"], llm.FailureExplanationResponse);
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

