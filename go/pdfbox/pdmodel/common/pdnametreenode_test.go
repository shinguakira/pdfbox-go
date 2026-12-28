package common

// Ported from
// pdfbox/src/test/java/org/apache/pdfbox/pdmodel/common/TestPDNameTreeNode.java,
// together with the PDIntegerNameTreeNode it drives, which is a test class in
// the same Java package.

import (
	"fmt"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// pdIntegerNameTreeNode is
// pdfbox/src/test/java/org/apache/pdfbox/pdmodel/common/PDIntegerNameTreeNode.java.
type pdIntegerNameTreeNode struct {
	PDNameTreeNode[*cos.Integer]
}

var _ NameTreeNode[*cos.Integer] = (*pdIntegerNameTreeNode)(nil)

func newPDIntegerNameTreeNode() *pdIntegerNameTreeNode {
	n := &pdIntegerNameTreeNode{}
	n.InitNameTreeNode(n)
	return n
}

func newPDIntegerNameTreeNodeOf(dic *cos.Dictionary) *pdIntegerNameTreeNode {
	n := &pdIntegerNameTreeNode{}
	n.InitNameTreeNodeOf(n, dic)
	return n
}

func (n *pdIntegerNameTreeNode) ConvertCOSToPD(base cos.Base) (*cos.Integer, error) {
	if base == nil {
		return nil, nil
	}
	value, ok := base.(*cos.Integer)
	if !ok {
		return nil, fmt.Errorf("integer expected here, but got %v", base)
	}
	return value, nil
}

func (n *pdIntegerNameTreeNode) CreateChildNode(dic *cos.Dictionary) NameTreeNode[*cos.Integer] {
	return newPDIntegerNameTreeNodeOf(dic)
}

// nameTreeFixture is the @BeforeEach of TestPDNameTreeNode.
type nameTreeFixture struct {
	node1, node2, node4, node5, node24 *pdIntegerNameTreeNode
}

func setUpNameTree(t *testing.T) nameTreeFixture {
	t.Helper()
	var f nameTreeFixture

	f.node5 = newPDIntegerNameTreeNode()
	names := map[string]*cos.Integer{
		"Actinium":  cos.GetInteger(89),
		"Aluminum":  cos.GetInteger(13),
		"Americium": cos.GetInteger(95),
		"Antimony":  cos.GetInteger(51),
		"Argon":     cos.GetInteger(18),
		"Arsenic":   cos.GetInteger(33),
		"Astatine":  cos.GetInteger(85),
	}
	f.node5.SetNames(names)

	f.node24 = newPDIntegerNameTreeNode()
	names = map[string]*cos.Integer{
		"Xenon":     cos.GetInteger(54),
		"Ytterbium": cos.GetInteger(70),
		"Yttrium":   cos.GetInteger(39),
		"Zinc":      cos.GetInteger(30),
		"Zirconium": cos.GetInteger(40),
	}
	f.node24.SetNames(names)

	f.node2 = newPDIntegerNameTreeNode()
	kids := kidsOrEmpty(f.node2)
	kids = append(kids, f.node5)
	f.node2.SetKids(kids)

	f.node4 = newPDIntegerNameTreeNode()
	kids = kidsOrEmpty(f.node4)
	kids = append(kids, f.node24)
	f.node4.SetKids(kids)

	f.node1 = newPDIntegerNameTreeNode()
	kids = kidsOrEmpty(f.node1)
	kids = append(kids, f.node2, f.node4)
	f.node1.SetKids(kids)

	return f
}

// kidsOrEmpty is the `if (kids == null) kids = new COSArrayList<>();` the Java
// test repeats before every add.
func kidsOrEmpty(n *pdIntegerNameTreeNode) []NameTreeNode[*cos.Integer] {
	if kids := n.Kids(); kids != nil {
		return kids.ToSlice()
	}
	return nil
}

func TestNameTreeUpperLimit(t *testing.T) {
	f := setUpNameTree(t)
	assertLimit(t, "Astatine", f.node5.UpperLimit(), "node5")
	assertLimit(t, "Astatine", f.node2.UpperLimit(), "node2")

	assertLimit(t, "Zirconium", f.node24.UpperLimit(), "node24")
	assertLimit(t, "Zirconium", f.node4.UpperLimit(), "node4")

	// Java asserts null; the port's absent limit is the empty string.
	assertLimit(t, "", f.node1.UpperLimit(), "node1")
}

func TestNameTreeLowerLimit(t *testing.T) {
	f := setUpNameTree(t)
	assertLimit(t, "Actinium", f.node5.LowerLimit(), "node5")
	assertLimit(t, "Actinium", f.node2.LowerLimit(), "node2")

	assertLimit(t, "Xenon", f.node24.LowerLimit(), "node24")
	assertLimit(t, "Xenon", f.node4.LowerLimit(), "node4")

	assertLimit(t, "", f.node1.LowerLimit(), "node1")
}

func assertLimit(t *testing.T, want, got, which string) {
	t.Helper()
	if got != want {
		t.Errorf("%s limit = %q, want %q", which, got, want)
	}
}

// TestNameTreeCycle is TestPDNameTreeNode.testCycle: "Test that kid cycles
// don't bring a stack overflow." A node that is its own kid is the shortest
// cycle there is.
func TestNameTreeCycle(t *testing.T) {
	treeNode := newPDIntegerNameTreeNode()
	list := []NameTreeNode[*cos.Integer]{treeNode} // 😮
	treeNode.SetKids(list)
	// assertDoesNotThrow
	if _, err := treeNode.TreeAsMap(); err != nil {
		t.Fatalf("getTreeAsMap: %v", err)
	}
}

// TestNameTreeTreeAsMapSkipsACycleAndKeepsTheNames is not in the Java test
// class. getTreeAsMap's javadoc promises "a flattened recursive map of names on
// ALL levels", and a cycle only has to be cut, not to take the node's own names
// with it: the node below holds one name and is its own kid, so the map holds
// that name once.
func TestNameTreeTreeAsMapSkipsACycleAndKeepsTheNames(t *testing.T) {
	treeNode := newPDIntegerNameTreeNode()
	treeNode.SetNames(map[string]*cos.Integer{"Neon": cos.GetInteger(10)})
	treeNode.SetKids([]NameTreeNode[*cos.Integer]{treeNode})

	got, err := treeNode.TreeAsMap()
	if err != nil {
		t.Fatalf("getTreeAsMap: %v", err)
	}
	if len(got) != 1 || got["Neon"] == nil || got["Neon"].IntValue() != 10 {
		t.Errorf("getTreeAsMap = %v, want only Neon = 10", got)
	}
}

// TestNameTreeTreeAsMap is not in the Java test class either: PDFMergerUtilityTest
// and SplitterTest exercise getTreeAsMap on documents. Here it runs on the
// fixture of TestPDNameTreeNode, whose root holds no names itself, so every
// entry in the answer came from a level below. The expected values are the ones
// setUp puts into node5 and node24.
func TestNameTreeTreeAsMap(t *testing.T) {
	f := setUpNameTree(t)

	got, err := f.node1.TreeAsMap()
	if err != nil {
		t.Fatalf("getTreeAsMap: %v", err)
	}
	want := map[string]int{
		"Actinium": 89, "Aluminum": 13, "Americium": 95, "Antimony": 51,
		"Argon": 18, "Arsenic": 33, "Astatine": 85,
		"Xenon": 54, "Ytterbium": 70, "Yttrium": 39, "Zinc": 30, "Zirconium": 40,
	}
	if len(got) != len(want) {
		t.Errorf("getTreeAsMap holds %d names, want %d", len(got), len(want))
	}
	for name, value := range want {
		if got[name] == nil || got[name].IntValue() != value {
			t.Errorf("getTreeAsMap[%q] = %v, want %d", name, got[name], value)
		}
	}

	// getNames answers THIS level only
	own, err := f.node1.Names()
	if err != nil {
		t.Fatalf("getNames: %v", err)
	}
	if len(own) != 0 {
		t.Errorf("the root's own names = %v, want none", own)
	}
}

// TestNameTreeTreeAsMapSkipsACycleAcrossLevels is the walk that the Splitter's
// own flattening of the destination name tree had a test for before
// PDNameTreeNode got getTreeAsMap: every name of every node below the root,
// and an end to the walk where a /Kids array is reached a second time. Here
// the second kid has the root among its own kids.
func TestNameTreeTreeAsMapSkipsACycleAcrossLevels(t *testing.T) {
	first := newPDIntegerNameTreeNode()
	first.SetNames(map[string]*cos.Integer{"a": cos.GetInteger(1), "b": cos.GetInteger(2)})
	second := newPDIntegerNameTreeNode()
	second.SetNames(map[string]*cos.Integer{"c": cos.GetInteger(3)})
	root := newPDIntegerNameTreeNode()
	root.SetKids([]NameTreeNode[*cos.Integer]{first, second})

	check := func(when string) {
		t.Helper()
		names, err := root.TreeAsMap()
		if err != nil {
			t.Fatalf("%s: %v", when, err)
		}
		if len(names) != 3 {
			t.Errorf("%s: the map holds %d names, want 3", when, len(names))
		}
		for name, want := range map[string]int{"a": 1, "b": 2, "c": 3} {
			if names[name] == nil || names[name].IntValue() != want {
				t.Errorf("%s: the map has %v for %q, want %d", when, names[name], name, want)
			}
		}
	}
	check("a tree")

	// the second kid now has the root among its own kids
	second.Dictionary().SetItem(cos.Kids, cos.NewArrayOf([]cos.Base{root.Dictionary()}))
	check("a tree with a cycle")
}
