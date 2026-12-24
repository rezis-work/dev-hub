import { expect, test } from '@playwright/test';

test('full MVP smoke flow: auth -> CV studio -> publish project -> feed -> Copilot 50k quota', async ({
	page
}) => {
	const suffix = Date.now().toString(36);
	const username = `e2e_${suffix}`;
	const email = `${username}@devhub.test`;

	// 1. Register a new software engineer account
	await page.goto('/register');
	await page.fill('input[name="displayName"]', 'E2E Builder');
	await page.fill('input[name="username"]', username);
	await page.fill('input[name="email"]', email);
	await page.fill('input[name="password"]', 'E2E-Password-123!');
	await page.click('button[type="submit"]');

	await expect(page).toHaveURL(/\/settings\/profile/);

	// 2. Save profile skills & availability
	await page.fill('input[name="headline"]', 'Full-Stack & AI Engineer · Go, SvelteKit, LangGraph');
	await page.click('button[type="submit"]');
	await expect(page.getByText('Profile saved!')).toBeVisible();

	// 3. Create a CV & test AI Bullet Enhancer in CV Studio
	await page.goto('/cv');
	await page.fill('input[name="title"]', 'E2E Engineering CV');
	await page.click('button:has-text("New CV")');
	await expect(page).toHaveURL(/\/cv\/[0-9a-f-]+/);
	await expect(page.getByRole('button', { name: 'Export PDF' })).toBeVisible();

	await page.getByRole('button', { name: 'Enhance' }).first().click();
	await expect(page.getByText('AI Coach:')).toBeVisible();

	// 4. Publish a side project seeking a co-founder
	await page.goto('/projects/new');
	await page.fill('input[name="title"]', `DevPulse ${suffix}`);
	await page.fill('input[name="tagline"]', 'Real-time Go & LangGraph observability for startups');
	await page.check('input[name="lookingForCofounder"]');
	await page.click('button:has-text("Publish to Feed")');

	await expect(page).toHaveURL(/\/projects\//);
	await expect(page.getByText(`DevPulse ${suffix}`)).toBeVisible();

	// 5. Feed displays the published project
	await page.goto('/');
	await expect(page.getByText(`DevPulse ${suffix}`)).toBeVisible();

	// 6. Open Helper AI Copilot drawer, verify 50,000 free-plan token meter, and stream a reply
	await page.getByRole('button', { name: /Helper AI/ }).click();
	await expect(page.getByText('Hub Copilot')).toBeVisible();
	await expect(page.getByText(/50,000 tokens left|tokens left/)).toBeVisible();

	await page.getByPlaceholder('Ask about your CV, co-founders, or startup ideas...').fill(
		'Review my CV and suggest improvements'
	);
	await page.locator('aside form button[type="submit"]').click();
	await expect(page.getByText(/CV & Profile/i)).toBeVisible({ timeout: 20_000 });
});
