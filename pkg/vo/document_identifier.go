package vo

import (
	"errors"

	"RDM.Core/pkg/utils"
)

type DocumentType string

const (
	CPF  DocumentType = "CPF"
	CNPJ DocumentType = "CNPJ"
)

type DocumentIdentifier struct {
	value string
	kind  DocumentType
}

func NewDocument(doc string) (DocumentIdentifier, error) {
	cleanDoc := utils.RemoveNonDigits(doc)

	if utils.IsCPF(cleanDoc) {
		return DocumentIdentifier{value: cleanDoc, kind: CPF}, nil
	}

	if utils.IsCNPJ(cleanDoc) {
		return DocumentIdentifier{value: cleanDoc, kind: CNPJ}, nil
	}

	return DocumentIdentifier{}, errors.New("documento inválido (deve ser CPF ou CNPJ)")
}

func (d DocumentIdentifier) Value() string {
	return d.value
}

func (d DocumentIdentifier) Type() DocumentType {
	return d.kind
}

func (d DocumentIdentifier) Equals(other DocumentIdentifier) bool {
	return d.value == other.value && d.kind == other.kind
}
