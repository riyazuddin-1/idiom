import { Link, useLocation } from "react-router-dom";

export default function Sidebar({
  header,
  footer,
  groups,
  className = "",
  width = "320px",
}) {
  const { pathname } = useLocation();

  return (
    <aside
      className={`bg-foreground p-4 flex flex-col sticky top-0 h-screen overflow-y-auto shrink-0 ${className}`}
      style={{ width }}
    >
      {header}
      <nav className="flex-1 space-y-2.5">
        {groups.map((group) => (
          <ul key={group.name} className="flex flex-col gap-1">
            {group.links.map((link, index) => {
              const active = link.isActive?.(pathname) ?? pathname === link.href;
              const classes = [
                "p-2 border",
                index === 0 ? "rounded-t-lg" : "",
                index === group.links.length - 1 ? "rounded-b-lg" : "",
                active
                  ? "bg-background border-contrast"
                  : "bg-foreground border-highlight hover:bg-highlight",
              ]
                .filter(Boolean)
                .join(" ");

              return (
                <li key={`${group.name}-${link.href}`}>
                  <Link
                    to={link.href}
                    state={link.state}
                    aria-current={active ? "page" : undefined}
                    className={`block w-full cursor-pointer ${classes}`}
                  >
                    {link.label}
                  </Link>
                </li>
              );
            })}
          </ul>
        ))}
      </nav>
      {footer}
    </aside>
  );
}
