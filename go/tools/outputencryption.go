package tools

// The encryption of a PDF written by a command-line tool. If an input is
// encrypted, the output is encrypted as well, with the permissions which all
// encrypted inputs grant.
//
//   - If the owner password was given with -ownerPassword, the output gets it
//     as owner password, and the password given with -password as user
//     password.
//   - If the inputs were opened with the owner password given with -password,
//     the output gets it as owner password, without user password.
//   - Otherwise the output gets the user password and a random owner password.
//
// Checking whether the tool may process the inputs at all is up to the tool.
//
// Port of org.apache.pdfbox.tools.OutputEncryption, which PDFBOX-6395 added to
// every tool that reads a PDF and writes another. It is package-private in the
// Java, and so it is here.

import (
	"crypto/rand"
	"encoding/hex"
	"io"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/encryption"
)

// optionalString is an option whose absence differs from an empty value: Java's
// null String from an empty one, which `flag.StringVar` cannot tell apart.
// -ownerPassword is the option that needs it, since `-ownerPassword ""` is an
// owner password of no characters and no -ownerPassword is none.
//
// picocli declares both password options with `arity = "0..1", interactive =
// true`, so that `-ownerPassword` with no value asks for the password on the
// console. The `flag` package has no optional value, and none of the
// `-password` options of this module prompts either: a missing value is a usage
// error here.
type optionalString struct {
	value string
	set   bool
}

// String is flag.Value's.
func (o *optionalString) String() string {
	if o == nil {
		return ""
	}
	return o.value
}

// Set is flag.Value's.
func (o *optionalString) Set(value string) error {
	o.value, o.set = value, true
	return nil
}

// given tells whether the option was on the command line, which is `!= null`.
// A tool that has no such option holds a nil, which is null as well.
func (o *optionalString) given() bool { return o != nil && o.set }

// orElse answers the value if the option was given, and the other where it was
// not, which is Java's `ownerPassword != null ? ownerPassword : password`.
func (o *optionalString) orElse(other string) string {
	if o.given() {
		return o.value
	}
	return other
}

// outputEncryption is what a tool collects of its inputs to encrypt its output
// with.
type outputEncryption struct {
	password      string
	ownerPassword *optionalString
	permission    *encryption.AccessPermission
	openedAsOwner bool
	noteWritten   bool
}

// newOutputEncryption takes the values of -password and -ownerPassword. A
// -password that was not given is the empty string, which is what Java turns
// its null into.
func newOutputEncryption(password string, ownerPassword *optionalString) *outputEncryption {
	return &outputEncryption{
		password:      password,
		ownerPassword: ownerPassword,
		openedAsOwner: true,
	}
}

// isOwner tells whether the document isn't encrypted or was opened with the
// owner password. It fails where the security handler can't be determined.
func isOwner(document *pdmodel.PDDocument) (bool, error) {
	if !document.IsEncrypted() {
		return true, nil
	}
	ap := document.CurrentAccessPermission()
	securityHandler, err := document.Encryption().SecurityHandler()
	if err != nil {
		return false, err
	}
	if _, standard := securityHandler.(*encryption.StandardSecurityHandler); standard {
		// the permissions are read only unless the document was opened with the
		// owner password
		return !ap.IsReadOnly(), nil
	}
	// there is no owner password with certificates
	return ap.IsOwnerPermission(), nil
}

// addInput adds an input document. Unencrypted documents are ignored. It fails
// where the security handler can't be determined.
func (o *outputEncryption) addInput(document *pdmodel.PDDocument) error {
	if !document.IsEncrypted() {
		return nil
	}
	// the permissions of the document, also if it was opened with the owner
	// password
	permissionBytes := int32(document.Encryption().Permissions())
	if o.permission == nil {
		o.permission = encryption.NewAccessPermissionOf(permissionBytes)
	} else {
		o.permission = encryption.NewAccessPermissionOf(
			o.permission.PermissionBytes() & permissionBytes)
	}
	owner, err := isOwner(document)
	if err != nil {
		return err
	}
	o.openedAsOwner = o.openedAsOwner && owner
	return nil
}

// apply applies the encryption to the output document, before it is saved. If
// no input is encrypted, any encryption the output has is removed. The notes
// about the passwords of the output are written to messages.
func (o *outputEncryption) apply(output *pdmodel.PDDocument, messages io.Writer) error {
	if o.permission == nil {
		if output.IsEncrypted() {
			output.SetAllSecurityToBeRemoved(true)
		}
		return nil
	}
	var owner, user string
	switch {
	case o.ownerPassword.given():
		owner = o.ownerPassword.value
		user = o.password
	case o.openedAsOwner:
		owner = o.password
		user = ""
		o.writeNote(messages, "Note: the output is encrypted with the given password as owner"+
			" password and without user password.")
	default:
		random, err := createRandomPassword()
		if err != nil {
			return err
		}
		owner = random
		user = o.password
		o.writeNote(messages, "Note: the output is encrypted with a random owner password,"+
			" use -ownerPassword to keep the owner password of the input.")
	}
	policy := encryption.NewStandardProtectionPolicy(owner, user,
		encryption.NewAccessPermissionOf(o.permission.PermissionBytes()))
	if err := policy.SetEncryptionKeyLength(256); err != nil {
		return err
	}
	return output.Protect(policy)
}

// writeNote writes a note the first time, and no later one: a tool that writes
// several documents says it once.
func (o *outputEncryption) writeNote(messages io.Writer, note string) {
	if !o.noteWritten {
		io.WriteString(messages, note+"\n")
		o.noteWritten = true
	}
}

// createRandomPassword is 16 random bytes, each as two hex digits.
func createRandomPassword() (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return hex.EncodeToString(random), nil
}
