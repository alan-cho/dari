import type { ComponentChildren } from "preact";
import { useRef } from "preact/hooks";
import { clampWidth, defaultLayout, type Layout } from "../state/layout.ts";

type Props = {
  visible: boolean;
  layout: Layout;
  onResize: (width: number, done: boolean) => void;
  chart: ComponentChildren;
  chat: ComponentChildren;
};

export function TradeView({ visible, layout, onResize, chart, chat }: Props) {
  const root = useRef<HTMLDivElement>(null);
  const widthAt = (clientX: number) => clampWidth(root.current!.getBoundingClientRect().right - clientX, window.innerWidth);
  return (
    <div id="trade" ref={root} class={visible ? "view" : "view hidden"} style={{ "--chat-width": `${layout.chatWidth}px` }}>
      {chart}
      {layout.chatCollapsed ? null : (
        <div
          class="divider"
          role="separator"
          aria-orientation="vertical"
          title="drag to resize, double-click to reset"
          onPointerDown={(event) => event.currentTarget.setPointerCapture(event.pointerId)}
          onPointerMove={(event) => event.currentTarget.hasPointerCapture(event.pointerId) && onResize(widthAt(event.clientX), false)}
          onPointerUp={(event) => onResize(widthAt(event.clientX), true)}
          onDblClick={() => onResize(clampWidth(defaultLayout.chatWidth, window.innerWidth), true)}
        />
      )}
      {chat}
    </div>
  );
}
