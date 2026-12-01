package server

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "camanche: not supported", http.StatusMethodNotAllowed)
		return
	}

	file, handler, err := r.FormFile("file")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		http.Error(w, "camanche: expected a multipart file field named file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if err := os.MkdirAll("media", 0755); err != nil {
		fmt.Println(err)
		http.Error(w, "camanche: could not create media directory", http.StatusInternalServerError)
		return
	}

	path := filepath.Join("media", handler.Filename)
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		http.Error(w, "camanche: file already exists", http.StatusConflict)
		return
	}
	if err != nil {
		fmt.Println(err)
		http.Error(w, "camanche: could not create file", http.StatusInternalServerError)
		return
	}

	_, copyErr := io.Copy(dst, file)
	closeErr := dst.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		fmt.Println(err)
		os.Remove(path)
		http.Error(w, "camanche: could not save file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Printf("camanche: File %s has been successfully uploaded!\n", handler.Filename)
}
