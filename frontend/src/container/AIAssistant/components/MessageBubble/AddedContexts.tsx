import cx from 'classnames';
import { Package } from '@signozhq/icons';
import { Typography } from '@signozhq/ui/typography';

import { MessageContext } from 'api/ai-assistant/chat';

import { useVariant } from '../../VariantContext';
import {
	AUTO_CONTEXT_ICONS,
	CONTEXT_TYPE_LABELS,
} from '../ChatInput/contextPicker';
import ContextPill from '../ChatInput/ContextPill/ContextPill';

import styles from './AddedContexts.module.scss';

interface AddedContextsProps {
	contexts: MessageContext[];
	placement?: 'message' | 'steering' | 'pending';
}

/** Explicit @-picks stay with the message. The page it came from is left out. */
export default function AddedContexts({
	contexts,
	placement = 'message',
}: AddedContextsProps): JSX.Element | null {
	const variant = useVariant();
	const picked = contexts.filter((ctx) => ctx.source === 'mention');
	if (picked.length === 0) {
		return null;
	}

	return (
		<div
			className={cx(styles.addedContexts, {
				[styles.message]: placement === 'message',
				[styles.steering]: placement === 'steering',
				[styles.pending]: placement === 'pending',
				[styles.compact]: variant === 'panel',
			})}
			data-testid="ai-added-contexts"
		>
			{picked.map((ctx) => (
				<ContextPill
					key={`${ctx.type}:${ctx.resourceId ?? ctx.resourceName}`}
					// The server may name a type this client predates.
					icon={AUTO_CONTEXT_ICONS[ctx.type] ?? Package}
					category={CONTEXT_TYPE_LABELS[ctx.type] ?? ctx.type}
					label={ctx.resourceName ?? ctx.resourceId ?? ''}
				/>
			))}
			{placement !== 'pending' && (
				<Typography
					as="span"
					variant="label"
					size="small"
					weight="medium"
					color="tertiary"
					textOverflow="visible"
				>
					added to context
				</Typography>
			)}
		</div>
	);
}
