---
title: Keyboard Shortcuts
description: Drive Pigeon without the mouse — every shortcut in one place.
weight: 16
icon: fa-solid fa-keyboard
menus:
  main:
    identifier: docs-shortcuts
    parent: docs
    weight: 16
    params:
      icon: fa-solid fa-keyboard
---

Most of Pigeon works without a mouse. Shortcuts fire when no dialog is open
and focus is not inside a text field.

## Anywhere

| Key | Action |
| --- | --- |
| `w` | Open the compose window |
| `/` | Jump to the search box |
| `v` | Open the current message in the wide preview |
| `a` | Open All inboxes — only when the sidebar shows that entry |
| `Esc` | Close the topmost layer — a dialog, the move-to dropdown, select mode, or search |

Layers close in a fixed order: dialogs and the compose window first, then
the move-to dropdown, then select mode, then search. With focus in the
search box, `Esc` leaves it straight away and drops an active search.

`a` does nothing unless “Unified inbox” is on in Settings and at least one
account has an inbox — the same condition under which the sidebar renders
the entry.

## Message list

| Key | Action |
| --- | --- |
| `↑` / `↓` | Move through the list (or sender groups when grouping is on); the reader follows |
| `Enter` / `Space` | Open the focused row — a message, thread or sender group |
| `Delete` | Delete the open message, or the checked ones in select mode |
| `Esc` | Leave select mode, then leave the search results |

## Sidebar

| Key | Action |
| --- | --- |
| `Enter` / `Space` | Open the focused row — All inboxes, Starred, or expand/collapse an account |

## Search box

| Key | Action |
| --- | --- |
| `Enter` | Run the search (ignored while an input method is still composing) |
| `Esc` | Leave the box, dropping an active search |

## Grouped reading pane

With “Group messages by sender” on and a sender open in the reader pane:

| Key | Action |
| --- | --- |
| `→` | Enter the group's message list from the group column, expanding the first message when none is open |
| `↑` / `↓` | Walk the messages in the group, expanding each as you go |
| `Enter` / `Space` | Expand or collapse the focused message |
| `←` | Return to the group column |

## Writing and replying

| Key | Action |
| --- | --- |
| `Ctrl+Enter` / `⌘+Enter` | Send the message |
| `Ctrl+S` / `⌘+S` | Save the draft |
| `↑` / `↓` | In the recipient field, move through the address suggestions |
| `Enter` / `Tab` | In the recipient field, accept the highlighted address suggestion |
| `Esc` | Close the compose window |

On macOS use `⌘` wherever `Ctrl` is listed.