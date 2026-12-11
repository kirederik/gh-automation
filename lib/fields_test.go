package lib

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("EffortForSize", func() {
	DescribeTable("maps a project Size to an issue Effort",
		func(size, effort string) {
			got, ok := EffortForSize(size)
			Expect(ok).To(BeTrue())
			Expect(got).To(Equal(effort))
		},
		Entry("XS is Low", "XS", "Low"),
		Entry("S is Low", "S", "Low"),
		Entry("M is Medium", "M", "Medium"),
		Entry("L is High", "L", "High"),
		Entry("? clears Effort", "?", ""),
		Entry("no Size clears Effort", "", ""),
	)

	It("leaves Effort alone for a Size it does not know", func() {
		_, ok := EffortForSize("XL")
		Expect(ok).To(BeFalse())
	})
})
