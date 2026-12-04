// Abstract host bridge for coverage fixtures. The embedding application
// implements these functions; the compiler only needs the declarations.
declare function __ts2goHost_registerCommand(name: string, description: string): void;
declare function __ts2goHost_commandArgs(): string;
declare function __ts2goHost_notify(message: string, kind: string): void;
declare function __ts2goHost_now(): number;
