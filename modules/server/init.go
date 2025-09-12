package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/wb-go/wbf/ginext"

	"base/container"
	"base/modules/config"
	"base/routing"
)

type Server struct {
	Serv             *http.Server
	ServiceContainer *container.ServiceContainer
}

func (s *Server) Init(errChan chan error) error {

	s.ServiceContainer = container.NewServiceContainer()
	container.SetGlobalContainer(s.ServiceContainer)


	engine := ginext.New()


	engine.Use(ginext.Logger())
	engine.Use(ginext.Recovery())


	engine.Static("/static", "./static")
	engine.StaticFile("/", "./static/index.html")


	routing.Mount(engine, s.ServiceContainer)


	go s.ServiceContainer.GetBackgroundProcessor().Start()

	addr := fmt.Sprintf("0.0.0.0:%d", config.GetConfig().AppPort)
	s.Serv = &http.Server{
		Addr:    addr,
		Handler: engine,
	}
	go func() {
		if err := s.Serv.ListenAndServe(); err != nil {
			errChan <- err
		}
	}()
	return nil
}

func (s *Server) SuccessfulMessage() string {
	return fmt.Sprintf("Server successfully started on address %s", s.Serv.Addr)
}

func (s *Server) Shutdown(ctx context.Context) error {

	if s.ServiceContainer != nil {
		s.ServiceContainer.Close()
	}
	return s.Serv.Shutdown(ctx)
}
