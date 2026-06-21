package pdf

import (
	"bytes"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// Encryptor applies AES-256 password protection. It implements
// domain.PDFEncryptor.
//
// Role model:
//   - userPassword  -> teacher: can open and print, but not modify/extract.
//   - ownerPassword -> principal/admin: full, unrestricted access.
type Encryptor struct{}

// NewEncryptor builds an Encryptor.
func NewEncryptor() *Encryptor { return &Encryptor{} }

// Protect encrypts the PDF. With no passwords it returns the input unchanged.
func (e *Encryptor) Protect(in []byte, userPassword, ownerPassword string) ([]byte, error) {
	if userPassword == "" && ownerPassword == "" {
		return in, nil
	}
	// pdfcpu needs an owner password to encrypt; default it to the user one so
	// a teacher-only password still produces a valid protected document.
	if ownerPassword == "" {
		ownerPassword = userPassword
	}
	if userPassword == "" {
		userPassword = ownerPassword
	}

	conf := model.NewAESConfiguration(userPassword, ownerPassword, 256)
	conf.Cmd = model.ENCRYPT
	// Teacher (user password) may print only; modification/extraction stay with
	// the principal who holds the owner password.
	conf.Permissions = model.PermissionsPrint

	var out bytes.Buffer
	if err := api.Encrypt(bytes.NewReader(in), &out, conf); err != nil {
		return nil, fmt.Errorf("encrypt pdf: %w", err)
	}
	return out.Bytes(), nil
}
