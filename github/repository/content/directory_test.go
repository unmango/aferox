package content

import (
	"github.com/google/go-github/v94/github"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Directory", func() {
	DescribeTable("Readdirnames respects the requested count", func(count int, want []string) {
		dir := &Directory{content: []*github.RepositoryContent{
			{Name: github.Ptr("one")},
			{Name: github.Ptr("two")},
		}}

		names, err := dir.Readdirnames(count)
		Expect(err).NotTo(HaveOccurred())
		Expect(names).To(Equal(want))
	},
		Entry("negative reads all entries", -1, []string{"one", "two"}),
		Entry("zero reads all entries", 0, []string{"one", "two"}),
		Entry("positive limits the result", 1, []string{"one"}),
		Entry("larger than the directory reads all entries", 3, []string{"one", "two"}),
	)

	It("returns an empty slice for an empty directory", func() {
		entries, err := (&Directory{}).Readdir(-1)
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(BeEmpty())
	})
})
