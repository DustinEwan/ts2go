declare function print(value: string): void;

const invalidTemplate: any = { raw: null };
print("before");
print(String.raw(invalidTemplate, 1));
