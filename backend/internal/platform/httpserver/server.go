package httpserver

import (
    "github.com/gin-gonic/gin"
)

type Server struct {
    router *gin.Engine
}

func New() *Server {
    router := gin.Default()

    return &Server{
        router: router,
    }
}

func (s *Server) Router() *gin.Engine {
    return s.router
}

func (s *Server) Run(addr string) error {
    return s.router.Run(addr)
}
