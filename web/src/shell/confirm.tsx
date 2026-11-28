import { modals } from '@mantine/modals';

export function confirm(options: { title: string; text: string; action: string; danger?: boolean }): Promise<boolean> {
  return new Promise((resolve) => {
    modals.openConfirmModal({
      title: options.title,
      children: options.text,
      centered: true,
      radius: 'lg',
      labels: { confirm: options.action, cancel: 'Cancel' },
      confirmProps: { color: options.danger === true ? 'red' : undefined, 'data-testid': 'confirm-ok' } as Record<string, unknown>,
      cancelProps: { variant: 'subtle', 'data-testid': 'confirm-cancel' } as Record<string, unknown>,
      onConfirm: () => resolve(true),
      onCancel: () => resolve(false),
      onClose: () => resolve(false),
    });
  });
}
