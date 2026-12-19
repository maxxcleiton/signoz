import { CircleStop, LassoSelect, ListEnd, Square } from '@signozhq/icons';
import { Button } from '@signozhq/ui/button';
import { Dropdown, type DropdownItemType } from '@signozhq/ui/dropdown';
import { Typography } from '@signozhq/ui/typography';
import type { ThreadInputMode } from 'api/ai-assistant/threadInputs.types';

interface InterruptMenuProps {
	canSteer: boolean;
	hasContext: boolean;
	disabledReason?: string;
	onSubmit: (mode: ThreadInputMode) => Promise<void>;
	onInterrupt: () => void;
}

export default function InterruptMenu({
	canSteer,
	hasContext,
	disabledReason,
	onSubmit,
	onInterrupt,
}: InterruptMenuProps): JSX.Element {
	const items: DropdownItemType[] = [];
	if (canSteer) {
		items.push({
			type: 'item',
			value: 'steer',
			label: 'Steer with message',
			testId: 'ai-chat-input-steer',
			prefix: <LassoSelect size={16} />,
			disabled: hasContext || disabledReason !== undefined,
			disabledTooltip: hasContext
				? 'Steer accepts text only. Remove context or queue this message.'
				: disabledReason,
			onClick: (): void => void onSubmit('steer'),
		});
	}
	items.push(
		{
			type: 'item',
			value: 'queue',
			label: 'Add message to queue',
			testId: 'ai-chat-input-queue',
			prefix: <ListEnd size={16} />,
			disabled: disabledReason !== undefined,
			disabledTooltip: disabledReason,
			onClick: (): void => void onSubmit('queue'),
		},
		{ type: 'separator', value: 'divider' },
		{
			type: 'item',
			value: 'interrupt',
			label: (
				<Typography
					as="span"
					variant="label"
					size="base"
					weight="regular"
					color="danger"
					textOverflow="wrap"
				>
					Interrupt
				</Typography>
			),
			testId: 'ai-chat-input-interrupt',
			prefix: <CircleStop size={16} />,
			danger: true,
			onClick: onInterrupt,
		},
	);

	return (
		<Dropdown
			items={items}
			aria-label="Interrupt or send a message"
			nativeButton
			align="end"
			side="top"
			testId="ai-chat-input-stop"
		>
			<Button
				variant="solid"
				size="sm"
				icon
				color="danger"
				aria-label="Interrupt or send a message"
			>
				<Square size={14} fill="currentColor" />
			</Button>
		</Dropdown>
	);
}
