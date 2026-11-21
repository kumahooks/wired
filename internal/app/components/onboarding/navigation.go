package onboarding

// currentPage returns the page under the cursor, clamped into the page range.
func (model *Model) currentPage() page {
	return onboardingPages[model.clampedPageIndex()]
}

// clampedPageIndex clamps the stored page index into the page range.
func (model *Model) clampedPageIndex() int {
	return min(max(model.pageIndex, 0), len(onboardingPages)-1)
}

// movePage shifts the current page by delta, wrapping over the page range.
func (model *Model) movePage(delta int) {
	pageCount := len(onboardingPages)
	model.pageIndex = (model.clampedPageIndex() + delta + pageCount) % pageCount
}
