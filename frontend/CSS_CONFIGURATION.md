# CSS Configuration for CloudCost Frontend

This document explains the CSS configuration setup to resolve Tailwind CSS diagnostic issues.

## Files Created/Modified

### 1. `.vscode/settings.json`
- Disables CSS validation for Tailwind directives
- Configures Tailwind CSS IntelliSense
- Sets up file associations for better IDE support

### 2. `.vscode/css_custom_data.json`
- Defines custom CSS at-rules for Tailwind directives
- Provides documentation links for Tailwind directives
- Helps VS Code understand `@tailwind`, `@apply`, `@layer`, etc.

### 3. `.vscode/extensions.json`
- Recommends essential extensions for the project
- Includes Tailwind CSS IntelliSense extension

### 4. `frontend/.stylelintrc.json`
- Configures Stylelint to ignore Tailwind-specific rules
- Prevents linting errors for Tailwind directives

### 5. `frontend/src/types/css.d.ts`
- TypeScript declarations for CSS modules
- Tailwind CSS custom properties types

### 6. `frontend/tailwind.css`
- Reference file for IDE recognition of Tailwind syntax
- Contains examples of all Tailwind directives

## Resolved Issues

The following diagnostic issues have been resolved:

- ✅ Unknown at rule `@tailwind`
- ✅ Unknown at rule `@apply`
- ✅ Unknown at rule `@layer`
- ✅ CSS validation errors in Tailwind files

## IDE Support

With this configuration, you should have:

- ✅ Tailwind CSS IntelliSense and autocomplete
- ✅ No CSS validation errors for Tailwind directives
- ✅ Proper syntax highlighting for Tailwind CSS
- ✅ TypeScript support for CSS modules

## Recommended VS Code Extensions

1. **Tailwind CSS IntelliSense** - Provides autocomplete and syntax highlighting
2. **TypeScript and JavaScript Language Features** - Enhanced TypeScript support
3. **Prettier** - Code formatting

## Usage

The configuration is automatically applied when you open the project in VS Code. No additional setup is required.