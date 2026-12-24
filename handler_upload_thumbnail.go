package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "unable to retrieve video", err)
		return
	}
	if video.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "not your video", nil)
		return
	}

	const MAX_MEMORY = 10 << 20
	err = r.ParseMultipartForm(MAX_MEMORY)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error retrieving thumbnail", err)
		return
	}

	imageFile, fheader, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "unable to parse form file", err)
		return
	}
	defer imageFile.Close()

	contentType := fheader.Header.Get("Content-Type")
	if contentType == "" {
		respondWithError(w, http.StatusBadRequest, "Missing Content-Type for thumbnail", nil)
		return
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid content type", err)
		return
	}
	if mediaType != "image/jpeg" && mediaType != "image/png" {
		respondWithError(w, http.StatusBadRequest, "invalid image type", err)
		return
	}

	//imageData, err := io.ReadAll(imageFile)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error reading image data", err)
		return
	}

	fileExt := mediaTypeToExt(contentType)

	//encodedVideo := base64.StdEncoding.EncodeToString(imageData)
	sizeByte := make([]byte, 32)
	_, _ = rand.Read(sizeByte)
	if err != nil {

	}

	// encoder := base64.NewEncoder(base64.StdEncoding, os.Stdout)
	// defer encoder.Close()
	fileName64 := base64.StdEncoding.EncodeToString(sizeByte) + "." + fileExt
	fileURL := filepath.Join(cfg.assetsRoot, fileName64)
	newFile, err := os.Create(fileURL)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating image file", err)
		return
	}
	_, err = io.Copy(newFile, imageFile)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating image file", err)
		return
	}

	tnURL := fmt.Sprintf("http://localhost:%s/%s", cfg.port, fileURL)
	video.ThumbnailURL = &tnURL
	err = cfg.db.UpdateVideo(video)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update video", err)
		return
	}
	respondWithJSON(w, http.StatusOK, video)
}
