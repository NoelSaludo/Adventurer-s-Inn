"use client";

import { useEffect, useRef, useState } from "react";
import { signOutAction } from "@/app/account-actions";

export function ManagerAccountMenu({ name }: { name: string }) {
  const [isOpen, setIsOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!isOpen) return;

    function closeOnOutsideClick(event: PointerEvent) {
      if (event.target instanceof Node && !menuRef.current?.contains(event.target)) {
        setIsOpen(false);
      }
    }

    function closeOnEscape(event: KeyboardEvent) {
      if (event.key === "Escape") setIsOpen(false);
    }

    document.addEventListener("pointerdown", closeOnOutsideClick);
    document.addEventListener("keydown", closeOnEscape);
    return () => {
      document.removeEventListener("pointerdown", closeOnOutsideClick);
      document.removeEventListener("keydown", closeOnEscape);
    };
  }, [isOpen]);

  return (
    <div className="manager-account-menu" ref={menuRef}>
      <button
        className="manager-account-trigger"
        type="button"
        aria-haspopup="dialog"
        aria-expanded={isOpen}
        onClick={() => setIsOpen((open) => !open)}
      >
        <span className="manager-account-avatar" aria-hidden="true">
          {name.trim().charAt(0).toUpperCase() || "M"}
        </span>
        <span className="manager-account-name">{name}</span>
        <span className="manager-account-chevron" aria-hidden="true" />
      </button>
      {isOpen && (
        <section className="manager-account-popover" role="dialog" aria-label="User account">
          <div className="manager-account-details">
            <span className="manager-account-label">User account</span>
            <strong>{name}</strong>
            <span>Manager account</span>
          </div>
          <form action={signOutAction}>
            <button className="manager-account-logout" type="submit">Log out</button>
          </form>
        </section>
      )}
    </div>
  );
}
