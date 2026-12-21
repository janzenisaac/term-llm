import { render, screen } from '@testing-library/preact';
import { expect, it } from 'vitest';
import { StoreContext } from '../app/context';
import { sanitizeSession } from '../domain/transcript';
import { AppStore } from '../stores/app-store';
import { testConfig } from '../stores/store-test-fixtures';
import { DotAvatar } from './DotAvatar';
import { Sidebar } from './Sidebar';

it('shows the Dot icon on idle and unread Dot chats, without losing fork provenance', () => {
  const store = new AppStore(testConfig);
  try {
    store.sessions.value = [
      sanitizeSession({ id: 'idle', name: 'Idle', dot_chat: true }),
      sanitizeSession({
        id: 'unread',
        name: 'Unread',
        dot_chat: true,
        branch_parent_session_id: 'source',
        branch_parent_number: 1941,
        attention_unseen: true,
      }),
      sanitizeSession({ id: 'other', name: 'Other', branch_parent_session_id: 'source' }),
    ];
    render(
      <StoreContext.Provider value={store}>
        <Sidebar />
      </StoreContext.Provider>,
    );
    const idle = screen.getByRole('button', { name: 'Idle — Dot conversation' });
    expect(idle.querySelector('.session-dot-icon')).toBeInTheDocument();
    const unread = screen.getByRole('button', {
      name: /Unread — Dot conversation — Fork of #1941/,
    });
    expect(unread.querySelector('.session-dot-icon')).toBeInTheDocument();
    expect(unread.querySelector('.session-fork-icon')).not.toBeInTheDocument();
    expect(unread.querySelector('.session-meta')).toHaveTextContent('Fork of #1941');
    const other = screen.getByRole('button', { name: /Other — Fork of an earlier path/ });
    expect(other.querySelector('.session-dot-icon')).not.toBeInTheDocument();
    expect(other.querySelector('.session-fork-icon')).toBeInTheDocument();
  } finally {
    store.dispose();
  }
});

it('uses multiple stable colors and draws the gaze separately from the bot body', () => {
  const { container, rerender } = render(
    <>
      <DotAvatar sessionId="same-chat" />
      <DotAvatar sessionId="different-chat" />
    </>,
  );
  const colors = () =>
    Array.from(container.querySelectorAll('.session-dot-icon circle'), (body) =>
      body.getAttribute('fill'),
    );
  const [initial, other] = colors();
  expect(initial).toMatch(/^#[a-f0-9]{6}$/);
  expect(other).not.toBe(initial);
  expect(container.querySelectorAll('.session-dot-eyes path')).toHaveLength(4);
  rerender(<DotAvatar sessionId="same-chat" />);
  expect(colors()).toEqual([initial]);
});
