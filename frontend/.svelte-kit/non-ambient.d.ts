
// this file is generated — do not edit it


declare module "svelte/elements" {
	export interface HTMLAttributes<T> {
		'data-sveltekit-keepfocus'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-noscroll'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-preload-code'?:
			| true
			| ''
			| 'eager'
			| 'viewport'
			| 'hover'
			| 'tap'
			| 'off'
			| undefined
			| null;
		'data-sveltekit-preload-data'?: true | '' | 'hover' | 'tap' | 'off' | undefined | null;
		'data-sveltekit-reload'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-replacestate'?: true | '' | 'off' | undefined | null;
	}
}

export {};


declare module "$app/types" {
	type MatcherParam<M> = M extends (param : string) => param is (infer U extends string) ? U : string;

	export interface AppTypes {
		RouteId(): "/(app)" | "/" | "/(app)/audit" | "/(app)/bookings" | "/(app)/dashboard" | "/(app)/invitations" | "/login" | "/logout" | "/(app)/lpr" | "/(app)/mysites" | "/(app)/people" | "/(app)/sessions" | "/(app)/sites" | "/(app)/visitor";
		RouteParams(): {
			
		};
		LayoutParams(): {
			"/(app)": Record<string, never>;
			"/": Record<string, never>;
			"/(app)/audit": Record<string, never>;
			"/(app)/bookings": Record<string, never>;
			"/(app)/dashboard": Record<string, never>;
			"/(app)/invitations": Record<string, never>;
			"/login": Record<string, never>;
			"/logout": Record<string, never>;
			"/(app)/lpr": Record<string, never>;
			"/(app)/mysites": Record<string, never>;
			"/(app)/people": Record<string, never>;
			"/(app)/sessions": Record<string, never>;
			"/(app)/sites": Record<string, never>;
			"/(app)/visitor": Record<string, never>
		};
		Pathname(): "/" | "/audit" | "/bookings" | "/dashboard" | "/invitations" | "/login" | "/logout" | "/lpr" | "/mysites" | "/people" | "/sessions" | "/sites" | "/visitor";
		ResolvedPathname(): `${"" | `/${string}`}${ReturnType<AppTypes['Pathname']>}`;
		Asset(): string & {};
	}
}