package minio

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestDocx(t *testing.T) {
	for _, tc := range []struct {
		name        string
		document    bool
		contentType string
		want        bool
	}{
		{"Word document", true, "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml", true},
		{"unrelated ZIP", false, "", false},
		{"misleading document name", true, "application/octet-stream", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var data bytes.Buffer
			z := zip.NewWriter(&data)
			w, err := z.Create("[Content_Types].xml")
			if err != nil {
				t.Fatal(err)
			}
			_, err = w.Write([]byte(`<Types><Override PartName="/word/document.xml" ContentType="` + tc.contentType + `"/></Types>`))
			if err != nil {
				t.Fatal(err)
			}
			if tc.document {
				w, err = z.Create("word/document.xml")
				if err != nil {
					t.Fatal(err)
				}
				_, err = w.Write([]byte("<document/>"))
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			if got := docx(bytes.NewReader(data.Bytes()), int64(data.Len())); got != tc.want {
				t.Fatalf("DOCX detection = %v", got)
			}
		})
	}
}
