import type { SteeringBlock } from '../../types';

import AddedContexts from './AddedContexts';
import styles from './MessageBubble.module.scss';

export default function SteeringMessage({
	inputId,
	content,
	contexts,
}: Omit<SteeringBlock, 'type'>): JSX.Element {
	return (
		<div
			className={styles.steering}
			data-testid={`ai-steering-${inputId}`}
			role="note"
			aria-label="Your message, received by Noz"
		>
			<p className={styles.text}>{content}</p>
			{contexts && <AddedContexts contexts={contexts} placement="steering" />}
		</div>
	);
}
