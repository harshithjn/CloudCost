declare module '*.css' {
    const content: { [className: string]: string };
    export default content;
}

declare module '*.module.css' {
    const classes: { [key: string]: string };
    export default classes;
}

// Tailwind CSS types
declare global {
    namespace CSS {
        interface Properties {
            '--tw-bg-opacity'?: string;
            '--tw-text-opacity'?: string;
            '--tw-border-opacity'?: string;
            '--tw-ring-opacity'?: string;
            '--tw-shadow'?: string;
            '--tw-shadow-color'?: string;
            '--tw-shadow-colored'?: string;
            '--tw-ring-offset-shadow'?: string;
            '--tw-ring-shadow'?: string;
            '--tw-ring-inset'?: string;
            '--tw-ring-offset-width'?: string;
            '--tw-ring-offset-color'?: string;
            '--tw-ring-color'?: string;
            '--tw-ring-width'?: string;
            '--tw-backdrop-blur'?: string;
            '--tw-backdrop-brightness'?: string;
            '--tw-backdrop-contrast'?: string;
            '--tw-backdrop-grayscale'?: string;
            '--tw-backdrop-hue-rotate'?: string;
            '--tw-backdrop-invert'?: string;
            '--tw-backdrop-opacity'?: string;
            '--tw-backdrop-saturate'?: string;
            '--tw-backdrop-sepia'?: string;
        }
    }
}