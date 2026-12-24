<script lang="ts">
	import type { CVContent, CVTemplate } from '$lib/types';

	let {
		content,
		template = 'classic'
	}: {
		content: CVContent;
		template?: CVTemplate;
	} = $props();

	const contactLinks = $derived(
		[
			content.email && { label: content.email, href: `mailto:${content.email}` },
			content.location && { label: content.location, href: '' },
			content.github && { label: content.github.replace(/^https?:\/\//, ''), href: content.github },
			content.linkedin && {
				label: content.linkedin.replace(/^https?:\/\//, ''),
				href: content.linkedin
			},
			content.website && {
				label: content.website.replace(/^https?:\/\//, ''),
				href: content.website
			}
		].filter(Boolean) as { label: string; href: string }[]
	);
</script>

<article
	class="cv-print-sheet mx-auto w-full max-w-[800px] rounded-xl border border-zinc-200 bg-white p-8 text-zinc-900 shadow-2xl sm:p-10 {template ===
	'classic'
		? 'font-serif'
		: 'font-sans'}"
>
	<!-- Header -->
	<header
		class={template === 'modern'
			? 'border-l-4 border-emerald-600 pl-4 pb-2'
			: 'border-b-2 border-zinc-900 pb-4 text-center'}
	>
		<h1 class="text-2xl font-bold tracking-tight text-zinc-950 sm:text-3xl">
			{content.full_name || 'Your Name'}
		</h1>
		{#if content.title}
			<p
				class="mt-1 text-sm font-medium {template === 'modern'
					? 'text-emerald-700'
					: 'text-zinc-700'}"
			>
				{content.title}
			</p>
		{/if}
		{#if contactLinks.length > 0}
			<div
				class="mt-2.5 flex flex-wrap gap-x-3 gap-y-1 font-sans text-xs text-zinc-600 {template ===
				'classic'
					? 'justify-center'
					: ''}"
			>
				{#each contactLinks as item, i}
					{#if i > 0}
						<span class="text-zinc-300">&middot;</span>
					{/if}
					{#if item.href}
						<a href={item.href} target="_blank" rel="noopener noreferrer" class="hover:underline">
							{item.label}
						</a>
					{:else}
						<span>{item.label}</span>
					{/if}
				{/each}
			</div>
		{/if}
	</header>

	<!-- Summary -->
	{#if content.summary.trim()}
		<section class="mt-5">
			<h2
				class="text-xs font-bold uppercase tracking-widest {template === 'modern'
					? 'text-emerald-700'
					: 'border-b border-zinc-300 pb-1 text-zinc-900'}"
			>
				Summary
			</h2>
			<p class="mt-2 text-sm leading-relaxed text-zinc-800">{content.summary}</p>
		</section>
	{/if}

	<!-- Skills -->
	{#if content.skills.length > 0}
		<section class="mt-5">
			<h2
				class="text-xs font-bold uppercase tracking-widest {template === 'modern'
					? 'text-emerald-700'
					: 'border-b border-zinc-300 pb-1 text-zinc-900'}"
			>
				Technical Skills
			</h2>
			{#if template === 'modern'}
				<div class="mt-2 flex flex-wrap gap-1.5">
					{#each content.skills as skill}
						<span
							class="rounded bg-zinc-100 px-2 py-0.5 font-mono text-[11px] font-medium text-zinc-800"
						>
							{skill}
						</span>
					{/each}
				</div>
			{:else}
				<p class="mt-2 text-sm text-zinc-800">{content.skills.join(' · ')}</p>
			{/if}
		</section>
	{/if}

	<!-- Experience -->
	{#if content.experience.length > 0}
		<section class="mt-5">
			<h2
				class="text-xs font-bold uppercase tracking-widest {template === 'modern'
					? 'text-emerald-700'
					: 'border-b border-zinc-300 pb-1 text-zinc-900'}"
			>
				Experience
			</h2>
			<div class="mt-3 space-y-4">
				{#each content.experience as exp}
					<div>
						<div class="flex flex-wrap items-baseline justify-between gap-2">
							<div>
								<h3 class="text-sm font-bold text-zinc-950">{exp.role || 'Role'}</h3>
								<p class="text-xs font-medium text-zinc-700">
									{exp.company}{exp.location ? ` · ${exp.location}` : ''}
								</p>
							</div>
							{#if exp.start_date || exp.end_date}
								<span class="font-sans text-xs text-zinc-500">
									{exp.start_date}{exp.start_date && exp.end_date ? ' – ' : ''}{exp.end_date}
								</span>
							{/if}
						</div>

						{#if exp.highlights.filter((h) => h.trim()).length > 0}
							<ul class="mt-1.5 list-disc space-y-1 pl-5 text-sm leading-snug text-zinc-800">
								{#each exp.highlights.filter((h) => h.trim()) as bullet}
									<li>{bullet}</li>
								{/each}
							</ul>
						{/if}
					</div>
				{/each}
			</div>
		</section>
	{/if}

	<!-- Projects -->
	{#if content.projects.length > 0}
		<section class="mt-5">
			<h2
				class="text-xs font-bold uppercase tracking-widest {template === 'modern'
					? 'text-emerald-700'
					: 'border-b border-zinc-300 pb-1 text-zinc-900'}"
			>
				Selected Projects
			</h2>
			<div class="mt-3 space-y-3">
				{#each content.projects as proj}
					<div>
						<div class="flex flex-wrap items-baseline justify-between gap-2">
							<div class="flex flex-wrap items-baseline gap-2">
								<h3 class="text-sm font-bold text-zinc-950">{proj.name || 'Project'}</h3>
								{#if proj.tech.length > 0}
									<span class="font-mono text-[11px] text-zinc-500">
										[{proj.tech.join(', ')}]
									</span>
								{/if}
							</div>
							{#if proj.url}
								<a
									href={proj.url}
									target="_blank"
									rel="noopener noreferrer"
									class="font-sans text-xs text-emerald-700 hover:underline"
								>
									{proj.url.replace(/^https?:\/\//, '')}
								</a>
							{/if}
						</div>
						{#if proj.description}
							<p class="mt-1 text-sm leading-snug text-zinc-800">{proj.description}</p>
						{/if}
					</div>
				{/each}
			</div>
		</section>
	{/if}

	<!-- Education -->
	{#if content.education.length > 0}
		<section class="mt-5">
			<h2
				class="text-xs font-bold uppercase tracking-widest {template === 'modern'
					? 'text-emerald-700'
					: 'border-b border-zinc-300 pb-1 text-zinc-900'}"
			>
				Education
			</h2>
			<div class="mt-2.5 space-y-2">
				{#each content.education as edu}
					<div class="flex flex-wrap items-baseline justify-between gap-2">
						<div>
							<p class="text-sm font-bold text-zinc-950">{edu.school}</p>
							<p class="text-xs text-zinc-700">{edu.degree}</p>
						</div>
						{#if edu.period}
							<span class="font-sans text-xs text-zinc-500">{edu.period}</span>
						{/if}
					</div>
				{/each}
			</div>
		</section>
	{/if}
</article>
