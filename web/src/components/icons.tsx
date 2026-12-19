// Small line icons (24px grid, stroke = currentColor). Kept in-house so the
// app has a consistent look without emoji or an icon font.
import type { SVGProps } from 'react'

const paths = {
  anchor: <><circle cx="12" cy="5" r="2" /><path d="M12 7v14M5 13a7 7 0 0 0 14 0M8.5 10h7" /></>,
  wave: <path d="M2 10c2.5 0 2.5-3 5-3s2.5 3 5 3 2.5-3 5-3 2.5 3 5 3M2 17c2.5 0 2.5-3 5-3s2.5 3 5 3 2.5-3 5-3 2.5 3 5 3" />,
  eye: <><path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="3" /></>,
  chest: <><path d="M4 10a8 5 0 0 1 16 0" /><rect x="3" y="10" width="18" height="10" rx="1.5" /><path d="M3 14h18M12 13v3" /></>,
  chain: <><rect x="2" y="9" width="11" height="6" rx="3" /><rect x="11" y="9" width="11" height="6" rx="3" /></>,
  skull: <><path d="M12 3a8 8 0 0 0-8 8c0 2.8 1.4 4.4 3 5.4V20h10v-3.6c1.6-1 3-2.6 3-5.4a8 8 0 0 0-8-8z" /><circle cx="9" cy="11.5" r="1.4" /><circle cx="15" cy="11.5" r="1.4" /><path d="M11 20v-2M13 20v-2" /></>,
  flag: <path d="M5 21V4M5 4h13l-3 4.5L18 13H5" />,
  crown: <path d="M3 19h18M4 16 3 7l5 4 4-6 4 6 5-4-1 9z" />,
  wheel: <><circle cx="12" cy="12" r="6" /><circle cx="12" cy="12" r="1.5" /><path d="M12 2v4M12 18v4M2 12h4M18 12h4M4.9 4.9l2.8 2.8M16.3 16.3l2.8 2.8M4.9 19.1l2.8-2.8M16.3 7.7l2.8-2.8" /></>,
  bolt: <path d="M13 2 4 14h7l-1 8 9-12h-7z" />,
  book: <><path d="M4 5a2 2 0 0 1 2-2h13v16H6a2 2 0 0 0-2 2z" /><path d="M4 21V5M8 7h7" /></>,
  user: <><circle cx="12" cy="8" r="4" /><path d="M4 21a8 8 0 0 1 16 0" /></>,
  mic: <><rect x="9" y="2" width="6" height="12" rx="3" /><path d="M5 11a7 7 0 0 0 14 0M12 18v4" /></>,
  more: <><circle cx="5" cy="12" r="1.2" /><circle cx="12" cy="12" r="1.2" /><circle cx="19" cy="12" r="1.2" /></>,
  close: <path d="M6 6l12 12M18 6 6 18" />,
  check: <path d="m5 12 5 5 9-10" />,
  share: <><path d="M12 3v12M7 8l5-5 5 5" /><path d="M5 13v6a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-6" /></>,
  ship: <><path d="M3 15h18l-2.5 5h-13z" /><path d="M12 3v12M12 4l6 8h-6M12 6l-5 6h5" /></>,
  ghost: <><path d="M5 21V10a7 7 0 0 1 14 0v11l-2.3-2-2.4 2-2.3-2-2.3 2-2.4-2z" /><circle cx="9.5" cy="10" r="1" /><circle cx="14.5" cy="10" r="1" /></>,
}

export type IconName = keyof typeof paths

export function Icon({ name, size = 20, ...rest }: { name: IconName; size?: number } & SVGProps<SVGSVGElement>) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={1.6}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
      {...rest}
    >
      {paths[name]}
    </svg>
  )
}
