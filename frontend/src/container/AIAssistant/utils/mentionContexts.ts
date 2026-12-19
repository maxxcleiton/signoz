import type { MessageContext } from 'api/ai-assistant/chat';

function toMention(reference: unknown): MessageContext | undefined {
	if (
		!reference ||
		typeof reference !== 'object' ||
		!('kind' in reference) ||
		!('resourceId' in reference)
	) {
		return undefined;
	}
	const { kind, resourceId } = reference;
	if (
		(kind !== 'dashboard' && kind !== 'alert' && kind !== 'service') ||
		typeof resourceId !== 'string' ||
		!resourceId
	) {
		return undefined;
	}
	const name = 'resourceName' in reference ? reference.resourceName : undefined;
	return {
		source: 'mention',
		type: kind,
		resourceId,
		...(typeof name === 'string' && name.trim() && { resourceName: name }),
	};
}

// Saved reply blocks have no typed schema. Keep the same checks for live receipts.
export function mentionContexts(
	mentions: unknown,
): MessageContext[] | undefined {
	if (!Array.isArray(mentions)) {
		return undefined;
	}
	const contexts = mentions.map(toMention).filter((item) => item !== undefined);
	return contexts.length ? contexts : undefined;
}
