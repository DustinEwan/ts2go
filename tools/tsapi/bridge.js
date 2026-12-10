#!/usr/bin/env node
'use strict';

const ts = require('typescript');
const path = require('path');

const SCHEMA_VERSION = 3;
const TYPESCRIPT_VERSION = ts.version;

// Set while serializing an object-literal method shorthand, so that the
// recursive pass over the same node emits a FunctionExpression rather than
// re-entering the object-literal branch below.
let objectLiteralMethodInitializer = false;

function normalizePath(p) {
  return String(p).replace(/\\/g, '/').replace(/^\.\//, '');
}

// Project sources live in a synthetic absolute directory so that TypeScript's
// module resolution behaves the same way as it would for a real project.
const virtualRoot = normalizePath(path.resolve(path.parse(process.cwd()).root, '__ts2go__'));
const tsLibDir = normalizePath(path.dirname(require.resolve('typescript')));

function absolutePath(p) {
  const normalized = normalizePath(p);
  return path.isAbsolute(normalized) ? normalized : normalizePath(path.resolve(virtualRoot, normalized));
}

function isTypeScriptLibFile(fileName) {
  const key = normalizePath(fileName);
  return key.startsWith(tsLibDir + '/') && !key.slice(tsLibDir.length + 1).includes('/');
}

function readRequest() {
  return new Promise((resolve, reject) => {
    const chunks = [];
    process.stdin.setEncoding('utf8');
    process.stdin.on('data', (chunk) => chunks.push(chunk));
    process.stdin.on('error', reject);
    process.stdin.on('end', () => {
      try {
        resolve(JSON.parse(chunks.join('') || '{}'));
      } catch (err) {
        reject(err);
      }
    });
  });
}

function position(sf, pos) {
  if (!sf) return { line: 1, column: 1 };
  const lc = sf.getLineAndCharacterOfPosition(Math.max(0, pos || 0));
  return { line: lc.line + 1, column: lc.character + 1 };
}

function serialize(sourceFile, checker, node, ctx) {
  if (!node) return null;

  const start = node.getStart ? node.getStart(sourceFile) : (node.pos || 0);
  const loc = position(sourceFile, start);
  const out = {
    kind: 'Unknown',
    originalKind: ts.SyntaxKind[node.kind] || String(node.kind),
    pos: start,
    end: node.end || start,
    line: loc.line,
    column: loc.column,
  };

  let type;
  try {
    type = checker.getTypeAtLocation(node);
    if (type) {
      out.type = checker.typeToString(type, node, ts.TypeFormatFlags.NoTruncation);
      const apparent = checker.getApparentType ? checker.getApparentType(type) : type;
      const then = checker.getPropertyOfType(apparent, 'then');
      if (then) {
        const thenType = checker.getTypeOfSymbolAtLocation(then, node);
        const signatures = checker.getSignaturesOfType
          ? checker.getSignaturesOfType(thenType, ts.SignatureKind.Call)
          : thenType.getCallSignatures();
        out.thenable = signatures.length > 0;
      }
    }
  } catch (_) {
    // Some synthetic nodes have no type; ignore.
  }

  const nodeSymbol = symbolOf(node, checker, ctx);
  if (nodeSymbol) out.symbol = nodeSymbol;

  const set = (key, value) => { if (value !== undefined) out[key] = value; };
  const child = (key, value) => {
    if (!value) return;
    const serialized = serialize(sourceFile, checker, value, ctx);
    if (!serialized) return;
    if (key === 'nameNode') {
      // Declaration names of imported/exported bindings are aliases; record
      // the declaration symbol so both files share the same symbol ID.
      const id = symbolOf(value, checker, ctx);
      if (id) serialized.symbol = id;
    }
    out[key] = serialized;
  };
  const children = (key, value) => {
    if (!value) return;
    const list = value.filter((item) => !!item).map((item) => serialize(sourceFile, checker, item, ctx));
    if (list.length) out[key] = list;
  };
  const text = () => node.getText ? node.getText(sourceFile) : '';
  const tokenText = () => node.operatorToken ? node.operatorToken.getText(sourceFile) : undefined;
  const modifiers = () => {
    if (!ts.canHaveModifiers || !ts.canHaveModifiers(node)) return undefined;
    const mods = ts.getModifiers(node) || [];
    return mods.map((m) => ts.SyntaxKind[m.kind]).filter((m) => !!m);
  };

  switch (node.kind) {
    case ts.SyntaxKind.SourceFile:
      out.kind = 'SourceFile';
      children('statements', node.statements);
      break;
    case ts.SyntaxKind.Identifier:
      out.kind = 'Identifier';
      set('text', node.text);
      break;
    case ts.SyntaxKind.PrivateIdentifier:
      out.kind = 'Identifier';
      set('text', node.text);
      set('private', true);
      break;
    case ts.SyntaxKind.NumericLiteral:
      out.kind = 'NumericLiteral';
      set('text', node.text);
      break;
    case ts.SyntaxKind.RegularExpressionLiteral:
      out.kind = 'RegularExpressionLiteral';
      {
        const literal = String(node.getText(sourceFile));
        const slash = literal.lastIndexOf('/');
        set('text', literal.slice(1, slash));
        set('regexFlags', literal.slice(slash + 1));
      }
      break;
    case ts.SyntaxKind.BigIntLiteral:
      out.kind = 'Unsupported';
      set('text', node.text);
      break;
    case ts.SyntaxKind.StringLiteral:
    case ts.SyntaxKind.NoSubstitutionTemplateLiteral:
      out.kind = 'StringLiteral';
      set('text', node.text);
      if (node.kind === ts.SyntaxKind.NoSubstitutionTemplateLiteral) set('raw', true);
      break;
    case ts.SyntaxKind.TrueKeyword:
      out.kind = 'BooleanLiteral';
      set('text', 'true');
      break;
    case ts.SyntaxKind.FalseKeyword:
      out.kind = 'BooleanLiteral';
      set('text', 'false');
      break;
    case ts.SyntaxKind.NullKeyword:
      out.kind = 'NullLiteral';
      break;
    case ts.SyntaxKind.ThisKeyword:
      out.kind = 'This';
      break;
    case ts.SyntaxKind.SuperKeyword:
      out.kind = 'Unsupported';
      set('text', 'super');
      break;
    case ts.SyntaxKind.BinaryExpression:
      out.kind = 'Binary';
      set('operator', tokenText());
      child('left', node.left);
      child('right', node.right);
      break;
    case ts.SyntaxKind.PrefixUnaryExpression: {
      out.kind = 'Unary';
      const full = text();
      const operand = node.operand ? node.operand.getText(sourceFile) : '';
      const raw = operand && full.endsWith(operand) ? full.slice(0, full.length - operand.length) : (ts.tokenToString(node.operator) || '');
      set('operator', node.operator === ts.SyntaxKind.MinusToken && raw === '--' ? '--' :
        (operand && full.endsWith(operand) ? raw : (ts.tokenToString(node.operator) || '')).trim());
      child('operand', node.operand);
      set('prefix', true);
      break;
    }
    case ts.SyntaxKind.VoidExpression:
      // `void expr` discards the result; keep the expression so async work
      // still starts and its callbacks still run.
      return serialize(sourceFile, checker, node.expression, ctx);
    case ts.SyntaxKind.TypeOfExpression:
      out.kind = 'Unary';
      set('operator', 'typeof');
      child('operand', node.expression);
      set('prefix', true);
      break;
    case ts.SyntaxKind.PostfixUnaryExpression: {
      out.kind = 'Unary';
      const full = text();
      const operand = node.operand ? node.operand.getText(sourceFile) : '';
      set('operator', (operand && full.startsWith(operand) ? full.slice(operand.length) : (ts.tokenToString(node.operator) || '')).trim());
      child('operand', node.operand);
      set('prefix', false);
      break;
    }
    case ts.SyntaxKind.ParenthesizedExpression:
      out.kind = 'Parenthesized';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.AsExpression:
    case ts.SyntaxKind.TypeAssertionExpression:
    case ts.SyntaxKind.NonNullExpression:
    case ts.SyntaxKind.SatisfiesExpression:
      out.kind = 'TypeWrapper';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.AwaitExpression:
      out.kind = 'Await';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.DeleteExpression:
      // `delete obj.prop` removes a property. The operand is a property
      // access or element access; the emitter lowers it to tsgo.Delete.
      out.kind = 'Delete';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.CallExpression:
      out.kind = 'Call';
      child('callee', node.expression);
      children('arguments', node.arguments);
      set('optional', !!node.questionDotToken);
      break;
    case ts.SyntaxKind.NewExpression:
      out.kind = 'New';
      child('callee', node.expression);
      children('arguments', node.arguments);
      break;
    case ts.SyntaxKind.PropertyAccessExpression:
      out.kind = 'Member';
      child('object', node.expression);
      set('name', node.name.text);
      set('computed', false);
      set('optional', !!node.questionDotToken);
      break;
    case ts.SyntaxKind.ElementAccessExpression:
      out.kind = 'Member';
      child('object', node.expression);
      child('computedExpression', node.argumentExpression);
      set('computed', true);
      set('optional', !!node.questionDotToken);
      break;
    case ts.SyntaxKind.ArrayLiteralExpression:
      out.kind = 'ArrayLiteral';
      children('elements', node.elements);
      break;
    case ts.SyntaxKind.ObjectLiteralExpression:
      out.kind = 'ObjectLiteral';
      children('properties', node.properties);
      break;
    case ts.SyntaxKind.ComputedPropertyName:
      // A computed property key, e.g. the `[expr]` in `{ [expr]: value }`.
      // Capture the bracketed expression so the emitter can build the key at
      // runtime instead of rejecting the object literal.
      out.kind = 'ComputedPropertyName';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.PropertyAssignment:
      out.kind = 'PropertyAssignment';
      child('nameNode', node.name);
      child('initializer', node.initializer);
      set('computed', node.name.kind === ts.SyntaxKind.ComputedPropertyName);
      break;
    case ts.SyntaxKind.ShorthandPropertyAssignment:
      out.kind = 'ShorthandPropertyAssignment';
      // The shorthand's own symbol can be a fresh transient symbol. Stamp
      // both the property and its identifier with the declaration's symbol
      // so emitted Go reads the local binding, not a synthetic unused one.
      const shorthandSymbol = symbolOf(node.name, checker, ctx);
      let declarationSymbol = null;
      try {
        const target = checker.getShorthandAssignmentValueSymbol
          ? checker.getShorthandAssignmentValueSymbol(node)
          : null;
        if (target) declarationSymbol = symbolID(target, ctx);
      } catch (_) {
        // Fall back to the identifier symbol.
      }
      const binding = declarationSymbol || shorthandSymbol;
      set('symbol', binding);
      child('nameNode', node.name);
      if (binding && out.nameNode) out.nameNode.symbol = binding;
      break;
    case ts.SyntaxKind.GetAccessor:
    case ts.SyntaxKind.SetAccessor:
      out.kind = 'Method';
      child('nameNode', node.name);
      children('parameters', node.parameters);
      child('body', node.body);
      out.modifiers = [ts.SyntaxKind[node.kind]];
      if (node.type) set('typeText', node.type.getText(sourceFile));
      break;
    case ts.SyntaxKind.MethodDeclaration:
    case ts.SyntaxKind.Constructor:
    case ts.SyntaxKind.FunctionExpression:
    case ts.SyntaxKind.ArrowFunction:
      // An object-literal method shorthand (`render(width) { ... }`) parses as
      // a MethodDeclaration too, but in that position it is a property whose
      // value is a function. Report it as the property assignment it is, so the
      // object-literal validator sees a form it can lower instead of a class
      // member kind it must reject. Only class members keep the 'Method' kind.
      if (!objectLiteralMethodInitializer &&
          node.kind === ts.SyntaxKind.MethodDeclaration &&
          node.parent && node.parent.kind === ts.SyntaxKind.ObjectLiteralExpression) {
        out.kind = 'PropertyAssignment';
        child('nameNode', node.name);
        objectLiteralMethodInitializer = true;
        try {
          child('initializer', node);
        } finally {
          objectLiteralMethodInitializer = false;
        }
        break;
      }
      out.kind = (!objectLiteralMethodInitializer && (node.kind === ts.SyntaxKind.MethodDeclaration || node.kind === ts.SyntaxKind.Constructor || node.kind === ts.SyntaxKind.ConstructorDeclaration)) ? 'Method' : 'FunctionExpression';
      if (node.kind === ts.SyntaxKind.Constructor || node.kind === ts.SyntaxKind.ConstructorDeclaration) set('name', 'constructor');
      child('nameNode', node.name);
      children('parameters', node.parameters);
      child('body', node.body);
      out.modifiers = modifiers() || [];
      if (node.asteriskToken) out.modifiers.push('AsteriskToken');
      if (node.type) set('typeText', node.type.getText(sourceFile));
      break;
    case ts.SyntaxKind.FunctionDeclaration:
      out.kind = 'FunctionDeclaration';
      child('nameNode', node.name);
      children('parameters', node.parameters);
      child('body', node.body);
      out.modifiers = modifiers() || [];
      if (node.asteriskToken) out.modifiers.push('AsteriskToken');
      if (node.type) set('typeText', node.type.getText(sourceFile));
      // An anonymous `export default function` has no name node, so the symbol
      // must be resolved from the module's default export; otherwise the
      // function is emitted under a fallback name while importers resolve the
      // real default-export symbol.
      if (!node.name && (out.modifiers || []).includes('DefaultKeyword') && !out.symbol) {
        try {
          const moduleSymbol = checker.getSymbolAtLocation(sourceFile);
          if (moduleSymbol) {
            const exports = checker.getExportsOfModule(moduleSymbol);
            for (const exp of exports) {
              if (exp.getName() === 'default' || exp.escapedName === 'default') {
                out.symbol = symbolID(exp, ctx);
                break;
              }
            }
          }
        } catch (_) {}
      }
      break;
    case ts.SyntaxKind.Parameter:
      out.kind = 'Parameter';
      child('nameNode', node.name);
      child('initializer', node.initializer);
      set('optional', !!node.questionToken);
      set('rest', !!node.dotDotDotToken);
      if (node.type) set('typeText', node.type.getText(sourceFile));
      set('modifiers', modifiers());
      break;
    case ts.SyntaxKind.Block:
      out.kind = 'Block';
      children('statements', node.statements);
      break;
    case ts.SyntaxKind.VariableStatement:
      out.kind = 'VariableStatement';
      child('declarationList', node.declarationList);
      break;
    case ts.SyntaxKind.VariableDeclarationList:
      out.kind = 'VariableDeclarationList';
      children('declarations', node.declarations);
      set('flags', node.flags);
      break;
    case ts.SyntaxKind.VariableDeclaration:
      out.kind = 'VariableDeclaration';
      child('nameNode', node.name);
      child('initializer', node.initializer);
      if (node.type) set('typeText', node.type.getText(sourceFile));
      break;
    case ts.SyntaxKind.ExpressionStatement:
      out.kind = 'ExpressionStatement';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.ReturnStatement:
      out.kind = 'Return';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.IfStatement:
      out.kind = 'If';
      child('condition', node.expression);
      child('then', node.thenStatement);
      child('else', node.elseStatement);
      break;
    case ts.SyntaxKind.WhileStatement:
      out.kind = 'While';
      child('condition', node.expression);
      child('body', node.statement);
      break;
    case ts.SyntaxKind.DoStatement:
      out.kind = 'DoWhile';
      child('body', node.statement);
      child('condition', node.expression);
      break;
    case ts.SyntaxKind.ForStatement:
      out.kind = 'For';
      child('initializer', node.initializer);
      child('condition', node.condition);
      child('incrementor', node.incrementor);
      child('body', node.statement);
      break;
    case ts.SyntaxKind.ForOfStatement:
      out.kind = 'ForOf';
      set('await', !!node.awaitModifier);
      child('left', node.initializer);
      child('right', node.expression);
      child('body', node.statement);
      break;
    case ts.SyntaxKind.ForInStatement:
      out.kind = 'ForIn';
      child('left', node.initializer);
      child('right', node.expression);
      child('body', node.statement);
      break;
    case ts.SyntaxKind.BreakStatement:
      out.kind = 'Break';
      break;
    case ts.SyntaxKind.ContinueStatement:
      out.kind = 'Continue';
      break;
    case ts.SyntaxKind.SwitchStatement:
      out.kind = 'Switch';
      child('expression', node.expression);
      children('clauses', node.caseBlock && node.caseBlock.clauses);
      break;
    case ts.SyntaxKind.CaseClause:
      out.kind = 'CaseClause';
      child('expression', node.expression);
      children('statements', node.statements);
      break;
    case ts.SyntaxKind.DefaultClause:
      out.kind = 'DefaultClause';
      children('statements', node.statements);
      break;
    case ts.SyntaxKind.ThrowStatement:
      out.kind = 'Throw';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.TryStatement:
      out.kind = 'Try';
      child('block', node.tryBlock);
      child('catch', node.catchClause);
      child('finally', node.finallyBlock);
      break;
    case ts.SyntaxKind.CatchClause:
      out.kind = 'Catch';
      set('text', node.whenClause ? node.whenClause.getText(sourceFile) : undefined);
      child('variable', node.variableDeclaration);
      child('body', node.block);
      break;
    case ts.SyntaxKind.ClassDeclaration:
      out.kind = 'ClassDeclaration';
      child('nameNode', node.name);
      children('members', node.members);
      set('modifiers', modifiers());
      children('heritage', node.heritageClauses);
      break;
    case ts.SyntaxKind.PropertyDeclaration:
      out.kind = 'PropertyDeclaration';
      child('nameNode', node.name);
      child('initializer', node.initializer);
      set('modifiers', modifiers());
      if (node.type) set('typeText', node.type.getText(sourceFile));
      break;
    case ts.SyntaxKind.EnumDeclaration:
      out.kind = 'EnumDeclaration';
      child('nameNode', node.name);
      children('members', node.members);
      set('modifiers', modifiers());
      break;
    case ts.SyntaxKind.EnumMember:
      out.kind = 'EnumMember';
      child('nameNode', node.name);
      child('initializer', node.initializer);
      break;
    case ts.SyntaxKind.InterfaceDeclaration:
      out.kind = 'TypeOnlyDeclaration';
      child('nameNode', node.name);
      set('modifiers', modifiers());
      break;
    case ts.SyntaxKind.TypeAliasDeclaration:
      out.kind = 'TypeOnlyDeclaration';
      child('nameNode', node.name);
      set('modifiers', modifiers());
      break;
    case ts.SyntaxKind.ModuleDeclaration:
      out.kind = 'Unsupported';
      set('text', 'namespace');
      break;
    case ts.SyntaxKind.ImportDeclaration:
      out.kind = 'Import';
      set('module', node.moduleSpecifier && node.moduleSpecifier.text);
      if (node.importClause && node.importClause.name) child('defaultName', node.importClause.name);
      if (node.importClause && node.importClause.namedBindings) {
        if (node.importClause.namedBindings.elements) {
          children('named', node.importClause.namedBindings.elements);
        } else if (node.importClause.namedBindings.name) {
          // import * as Name from '...' — namespace import. Imports are never
          // lowered (they resolve at the type level), so record the binding's
          // local name node so the validator can track the symbol.
          child('nameNode', node.importClause.namedBindings.name);
        } else {
          out.kind = 'Unsupported';
          set('text', 'import *');
        }
      }
      break;
    case ts.SyntaxKind.ImportSpecifier:
      out.kind = 'ImportSpecifier';
      child('nameNode', node.name);
      if (node.propertyName) set('imported', node.propertyName.text);
      break;
    case ts.SyntaxKind.ExportDeclaration:
      out.kind = 'ExportDeclaration';
      set('module', node.moduleSpecifier && node.moduleSpecifier.text);
      children('named', node.exportClause && node.exportClause.elements);
      break;
    case ts.SyntaxKind.ExportSpecifier:
      out.kind = 'ExportSpecifier';
      child('nameNode', node.name);
      if (node.propertyName) set('local', node.propertyName.text);
      break;
    case ts.SyntaxKind.ExportAssignment:
      out.kind = 'Unsupported';
      set('text', 'export =');
      break;
    case ts.SyntaxKind.TemplateHead:
    case ts.SyntaxKind.TemplateMiddle:
    case ts.SyntaxKind.TemplateTail:
      out.kind = 'StringLiteral';
      set('text', node.text);
      set('raw', true);
      break;
    case ts.SyntaxKind.TemplateExpression:
      out.kind = 'Template';
      child('head', node.head);
      children('spans', node.templateSpans);
      break;
    case ts.SyntaxKind.TemplateSpan:
      out.kind = 'TemplateSpan';
      child('expression', node.expression);
      child('literal', node.literal);
      break;
    case ts.SyntaxKind.ConditionalExpression:
      out.kind = 'Conditional';
      child('condition', node.condition);
      child('whenTrue', node.whenTrue);
      child('whenFalse', node.whenFalse);
      break;
    case ts.SyntaxKind.SpreadElement:
    case ts.SyntaxKind.SpreadAssignment:
      out.kind = 'Spread';
      child('expression', node.expression);
      break;
    case ts.SyntaxKind.ObjectBindingPattern:
    case ts.SyntaxKind.ArrayBindingPattern:
      out.kind = node.kind === ts.SyntaxKind.ObjectBindingPattern ? 'ObjectPattern' : 'ArrayPattern';
      children('elements', node.elements);
      break;
    case ts.SyntaxKind.BindingElement:
      out.kind = 'BindingElement';
      child('nameNode', node.name);
      if (node.propertyName) set('imported', node.propertyName.text);
      child('initializer', node.initializer);
      if (node.dotDotDotToken) set('rest', true);
      else if (node.propertyName && node.propertyName.kind !== ts.SyntaxKind.Identifier &&
               node.propertyName.kind !== ts.SyntaxKind.StringLiteral &&
               node.propertyName.kind !== ts.SyntaxKind.NumericLiteral) set('computed', true);
      break;
    case ts.SyntaxKind.EmptyStatement:
      out.kind = 'Empty';
      break;
    case ts.SyntaxKind.DebuggerStatement:
      out.kind = 'Unsupported';
      set('text', 'debugger');
      break;
    default:
      out.kind = 'Unsupported';
      set('text', text().slice(0, 120));
      break;
  }

  return out;
}

function symbolOf(node, checker, ctx) {
  let symbol;
  try {
    symbol = checker.getSymbolAtLocation(node);
  } catch (_) {
    return null; // Tokens without declarations have no symbol.
  }
  if (!symbol) return null;
  if ((symbol.flags & ts.SymbolFlags.Alias) !== 0 && checker.getAliasedSymbol) {
    try {
      symbol = checker.getAliasedSymbol(symbol) || symbol;
    } catch (_) {
      // Keep the alias symbol when it cannot be resolved.
    }
  }
  return symbolID(symbol, ctx);
}

function symbolKind(symbol) {
  const declarations = symbol.declarations || (symbol.valueDeclaration ? [symbol.valueDeclaration] : []);
  for (const declaration of declarations) {
    if (!declaration || !declaration.kind) continue;
    if (declaration.kind === ts.SyntaxKind.ClassDeclaration ||
        declaration.kind === ts.SyntaxKind.ClassExpression) {
      return 'class';
    }
  }
  return '';
}

function symbolID(symbol, ctx) {
  if (ctx.symbolIDs.has(symbol)) return ctx.symbolIDs.get(symbol);
  const id = 's' + (ctx.symbolIDs.size + 1);
  ctx.symbolIDs.set(symbol, id);
  ctx.symbols[id] = {
    name: symbol.getName(),
    file: symbol.valueDeclaration ? ctx.displayPath(symbol.valueDeclaration.getSourceFile().fileName) : '',
    kind: symbolKind(symbol),
  };
  return id;
}

function diagnosticValue(d, sourceFile, displayPath) {
  const loc = sourceFile ? position(sourceFile, d.start || 0) : { line: 1, column: 1 };
  return {
    file: sourceFile ? displayPath(sourceFile.fileName) : '',
    start: d.start || 0,
    length: d.length || 0,
    line: loc.line,
    column: loc.column,
    code: d.code,
    category: ts.DiagnosticCategory[d.category] || 'Error',
    message: ts.flattenDiagnosticMessageText(d.messageText, '\n'),
  };
}

async function main() {
  const request = await readRequest();
  const files = new Map();       // absolute normalized path -> source text
  const requestPaths = new Map(); // absolute normalized path -> path from the request
  for (const f of request.files || []) {
    const key = absolutePath(f.path);
    files.set(key, f.text || '');
    requestPaths.set(key, String(f.path));
  }
  const displayPath = (fileName) => {
    const key = normalizePath(fileName);
    return requestPaths.has(key) ? requestPaths.get(key) : key;
  };

  // Ambient Node.js globals. ts2go targets Node-compatible extensions, so a
  // minimal NodeJS namespace (signals, timeout types) is always available for
  // type-checking without pulling in @types/node. Virtual file keeps it
  // hermetic and off the request file list.
  const NODEJS_AMBIENT_PATH = '/__ts2go_ambient_nodejs.d.ts';
  const NODEJS_AMBIENT = `// ts2go ambient NodeJS namespace (type-check only).\ndeclare namespace NodeJS {\n  type Signals =\n    | 'SIGABRT' | 'SIGALRM' | 'SIGBUS' | 'SIGCHLD' | 'SIGCONT'\n    | 'SIGFPE' | 'SIGHUP' | 'SIGILL' | 'SIGINT' | 'SIGIO'\n    | 'SIGIOT' | 'SIGPIPE' | 'SIGPOLL' | 'SIGPROF' | 'SIGPWR'\n    | 'SIGQUIT' | 'SIGRTMAX' | 'SIGRTMIN' | 'SIGSEGV' | 'SIGSTKFLT'\n    | 'SIGSTOP' | 'SIGSYS' | 'SIGTERM' | 'SIGTIME' | 'SIGTRAP'\n    | 'SIGTSTP' | 'SIGTTIN' | 'SIGTTOU' | 'SIGURG' | 'SIGUSR1'\n    | 'SIGUSR2' | 'SIGVTALRM' | 'SIGWINCH' | 'SIGXCPU' | 'SIGXFSZ';\n  type Timeout = any;\n  type Immediate = any;\n  type Interval = any;\n  type UncaughtExceptionDomainEmitter = any;\n  type Process = any;\n  type HRTime = [number, number];\n  type ExitCode = number | string | null;\n  type Buffer = any;\n  type TypedArray = any;\n  type CallableFunction = any;\n  type NewableFunction = any;\n  type ErrnoException = any;\n}\n`;
  {
    const ambientKey = absolutePath(NODEJS_AMBIENT_PATH);
    if (!files.has(ambientKey)) {
      files.set(ambientKey, NODEJS_AMBIENT);
    }
  }

  const compilerOptions = Object.assign({
    target: ts.ScriptTarget.ES2020,
    module: ts.ModuleKind.ESNext,
    moduleResolution: ts.ModuleResolutionKind.Bundler,
    strict: true,
    noEmit: true,
    skipLibCheck: true,
    types: [],
    lib: ['lib.es2020.d.ts'],
    allowJs: true,
    checkJs: false,
  }, request.compilerOptions || {});

  if (typeof compilerOptions.target === 'string') {
    compilerOptions.target = ts.ScriptTarget[compilerOptions.target] ?? ts.ScriptTarget.ES2020;
  }
  if (typeof compilerOptions.module === 'string') {
    compilerOptions.module = ts.ModuleKind[compilerOptions.module] ?? ts.ModuleKind.ESNext;
  }
  if (typeof compilerOptions.moduleResolution === 'string') {
    compilerOptions.moduleResolution = ts.ModuleResolutionKind[compilerOptions.moduleResolution] ?? ts.ModuleResolutionKind.Bundler;
  }
  // Snapshots are type-check only, so explicit .ts/.tsx import paths are valid.
  if (compilerOptions.allowImportingTsExtensions === undefined &&
      (compilerOptions.noEmit || compilerOptions.emitDeclarationOnly)) {
    compilerOptions.allowImportingTsExtensions = true;
  }

  const host = ts.createCompilerHost(compilerOptions, true);
  const originalGetSourceFile = host.getSourceFile.bind(host);
  const originalFileExists = host.fileExists.bind(host);
  const originalReadFile = host.readFile.bind(host);
  const originalDirectoryExists = host.directoryExists ? host.directoryExists.bind(host) : () => false;
  const originalGetDirectories = host.getDirectories ? host.getDirectories.bind(host) : () => [];
  const originalRealpath = host.realpath ? host.realpath.bind(host) : (fileName) => fileName;

  // Virtual files take precedence; only TypeScript's own lib files may come
  // from disk, so project sources stay hermetic.
  const virtualFileExists = (fileName) => {
    return files.has(absolutePath(fileName)) ||
      (isTypeScriptLibFile(fileName) && originalFileExists(fileName));
  };
  const virtualReadFile = (fileName) => {
    const key = absolutePath(fileName);
    if (files.has(key)) return files.get(key);
    return isTypeScriptLibFile(fileName) ? originalReadFile(fileName) : undefined;
  };
  const virtualDirectoryExists = (dirName) => {
    const key = normalizePath(dirName);
    const prefix = key.endsWith('/') ? key : key + '/';
    for (const fileName of files.keys()) {
      if (fileName.startsWith(prefix)) return true;
    }
    return key === tsLibDir && originalDirectoryExists(dirName);
  };
  const virtualGetDirectories = (dirName) => {
    const key = normalizePath(dirName);
    const prefix = key.endsWith('/') ? key : key + '/';
    const names = new Set();
    for (const fileName of files.keys()) {
      if (!fileName.startsWith(prefix)) continue;
      const parts = fileName.slice(prefix.length).split('/');
      if (parts.length > 1) names.add(parts[0]);
    }
    return names.size ? Array.from(names) : (key === tsLibDir ? originalGetDirectories(dirName) : []);
  };
  const virtualRealpath = (fileName) => {
    return files.has(absolutePath(fileName)) ? fileName : originalRealpath(fileName);
  };

  host.getCanonicalFileName = (fileName) => normalizePath(fileName);
  host.getCurrentDirectory = () => virtualRoot;
  host.fileExists = virtualFileExists;
  host.readFile = virtualReadFile;
  host.directoryExists = virtualDirectoryExists;
  host.getDirectories = virtualGetDirectories;
  host.realpath = virtualRealpath;
  host.getSourceFile = (fileName, languageVersion, onError, shouldCreateNewSourceFile) => {
    const key = absolutePath(fileName);
    if (files.has(key)) {
      return ts.createSourceFile(key, files.get(key), languageVersion, true, ts.ScriptKind.TS);
    }
    if (isTypeScriptLibFile(fileName)) {
      return originalGetSourceFile(fileName, languageVersion, onError, shouldCreateNewSourceFile);
    }
    return undefined;
  };

  // Resolve relative imports against the virtual file system rather than the
  // real disk, including extensionless names and directory index files.
  const moduleResolutionHost = {
    fileExists: virtualFileExists,
    readFile: virtualReadFile,
    directoryExists: virtualDirectoryExists,
    getDirectories: virtualGetDirectories,
    getCurrentDirectory: () => virtualRoot,
    getCanonicalFileName: host.getCanonicalFileName,
    useCaseSensitiveFileNames: host.useCaseSensitiveFileNames,
    realpath: virtualRealpath,
    trace: host.trace ? host.trace.bind(host) : undefined,
  };
  host.resolveModuleNames = (moduleNames, containingFile, _reusedNames, _redirectedReference, options) => {
    return moduleNames.map((moduleName) => {
      try {
        const resolved = ts.resolveModuleName(
          moduleName, containingFile, options || compilerOptions, moduleResolutionHost,
        ).resolvedModule;
        if (!resolved) return undefined;
        return Object.assign({}, resolved, {
          resolvedFileName: absolutePath(resolved.resolvedFileName),
        });
      } catch (_) {
        return undefined;
      }
    });
  };

  const rootNames = Array.from(files.keys());
  const program = ts.createProgram(rootNames, compilerOptions, host);
  const checker = program.getTypeChecker();
  // JavaScript sources are compiled, not type-checked: implicit-any and
  // member-access diagnostics from .js/.mjs/.cjs files are dropped, matching
  // checkJs:false. Syntax diagnostics still apply.
  const isJavaScriptFile = (file) => file && /\.(js|mjs|cjs|jsx)$/i.test(file.fileName || "");
  const diagnostics = ts.getPreEmitDiagnostics(program)
    .filter((d) => {
      if (!d.file || !isJavaScriptFile(d.file)) return true;
      const code = d.code;
      // 7xxx/8xxx are type-check diagnostics; 1xxx are syntax.
      return code < 1000 || code >= 9000;
    })
    .map((d) => diagnosticValue(d, d.file, displayPath));

  const ctx = { symbolIDs: new Map(), symbols: {}, displayPath };
  const ambientSerializeKey = normalizePath(absolutePath(NODEJS_AMBIENT_PATH));
  const serializedFiles = [];
  for (const fileName of rootNames.slice().sort()) {
    // The ambient NodeJS namespace file is a type-check-only declaration; it
    // must not be serialized as compilable source.
    if (normalizePath(fileName) === ambientSerializeKey) continue;
    const sf = program.getSourceFile(fileName) || program.getSourceFiles().find((candidate) => {
      return normalizePath(candidate.fileName) === fileName;
    });
    if (!sf) continue;
    serializedFiles.push({
      path: displayPath(fileName),
      ast: serialize(sf, checker, sf, ctx),
    });
  }

  process.stdout.write(JSON.stringify({
    schemaVersion: SCHEMA_VERSION,
    typescriptVersion: TYPESCRIPT_VERSION,
    diagnostics,
    files: serializedFiles,
    symbols: ctx.symbols,
  }));
}

main().catch((err) => {
  process.stderr.write(String(err && err.stack ? err.stack : err) + '\n');
  process.exit(1);
});
