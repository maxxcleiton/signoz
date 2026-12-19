import { Typography } from '@signozhq/ui/typography';
import type { ThreadInputStatus } from 'api/ai-assistant/threadInputs.types';

import type { useThreadInputs } from '../../hooks/useThreadInputs';

import ThreadInputRow from './ThreadInputRow';
import styles from './ThreadInputs.module.scss';

interface ThreadInputsProps {
	inputs: ReturnType<typeof useThreadInputs>;
	canSend: boolean;
}

const statusLabels: Record<ThreadInputStatus, string | null> = {
	queued: 'Queued',
	sending: 'Sending…',
	ignored: 'Ignored',
	failed: 'Failed',
	held: 'On hold',
	accepted: null,
	dismissed: null,
	canceled: null,
	started: null,
};

export default function ThreadInputs({
	inputs,
	canSend,
}: ThreadInputsProps): JSX.Element | null {
	const { error } = inputs;
	const rows = inputs.items.flatMap((input) => {
		const statusLabel = statusLabels[input.status];
		if (!statusLabel) {
			return [];
		}
		return (
			<ThreadInputRow
				key={input.inputId}
				input={input}
				inputs={inputs}
				statusLabel={statusLabel}
				canSend={canSend}
			/>
		);
	});
	if (!rows.length && !error) {
		return null;
	}

	return (
		<>
			{rows.length > 0 && (
				<ol
					className={styles.list}
					aria-label="Follow-ups and steering"
					data-testid="ai-thread-inputs"
				>
					{rows}
				</ol>
			)}
			{error && (
				<div className={styles.error} role="alert" data-testid="ai-input-error">
					<Typography
						as="p"
						variant="paragraph"
						size="small"
						weight="medium"
						color="danger"
						textOverflow="wrap"
					>
						{error}
					</Typography>
				</div>
			)}
		</>
	);
}
