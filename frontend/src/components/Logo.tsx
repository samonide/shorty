import React from 'react';

export default function Logo({ className = 'h-7 w-auto' }: { className?: string }) {
    return (
        <div className={`flex items-center gap-2 font-semibold ${className}`}>
            <svg width="28" height="28" viewBox="0 0 32 32" fill="none" xmlns="http://www.w3.org/2000/svg" className="drop-shadow-sm">
                <rect x="2" y="2" width="28" height="28" rx="6" className="fill-indigo-600 dark:fill-indigo-500" />
                <path d="M11.5 18.5a4 4 0 0 1 0-5.66l3.34-3.34a4 4 0 0 1 5.66 0c.4.4.7.87.9 1.37" stroke="white" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
                <path d="M20.5 13.5a4 4 0 0 1 0 5.66l-3.34 3.34a4 4 0 0 1-5.66 0 4 4 0 0 1-.9-1.37" stroke="white" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
            <span className="text-lg tracking-tight bg-clip-text text-transparent bg-gradient-to-r from-indigo-600 via-indigo-500 to-indigo-400 dark:from-indigo-400 dark:via-indigo-300 dark:to-indigo-200">Shorty</span>
        </div>
    );
}
