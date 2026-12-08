use std::env;

use tonic::{transport::Server, Request, Response, Status};

use ticketera::obtener_evento_server::{ObtenerEvento, ObtenerEventoServer};
use ticketera::listar_eventos_server::{ListarEventosServer, ListarEventos};
use ticketera::{EventRequest, EventReply, ListRequest, ListReply};

pub mod ticketera {
    tonic::include_proto!("ticketera");
}

#[derive(Default)]
pub struct MyEvent {}

#[derive(Default)]
pub struct MyListEvent {}

#[tonic::async_trait]
impl ObtenerEvento for MyEvent {
    async fn get_evento(
        &self,
        request: Request<EventRequest>,
    ) -> Result<Response<EventReply>, Status> {
        println!("got an event: {:?}", request);

        let reply = EventReply {
            id: format!("resultado"),
            nombre: format!("resultado"),
            fecha: format!("resultado"),
            estado: format!("resultado"),
        };

        Ok(Response::new(reply))
    }
}

#[tonic::async_trait]
impl ListarEventos for MyListEvent {
    async fn list_evento(
        &self,
        _request: Request<ListRequest>,
    ) -> Result<Response<ListReply>, Status> {
        let eventos: Vec<EventReply> = vec![EventReply {
            id: format!("resultado"),
            nombre: format!("resultado"),
            fecha: format!("resultado"),
            estado: format!("resultado"),
        }];
        let reply = ListReply {
            list: eventos,
        };

        Ok(Response::new(reply))
    }
}


#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let addr = env::var("BIND_ADDR")
        .unwrap_or_else(|_| "[::1]:50051".to_string())
        .parse()?;
    let event =  MyEvent::default();
    let list = MyListEvent::default();

    let (health_reporter, health_service) = tonic_health::server::health_reporter();

    health_reporter
        .set_serving::<ObtenerEventoServer<MyEvent>>()
        .await;
    health_reporter
        .set_serving::<ListarEventosServer<MyListEvent>>()
        .await;

    Server::builder()
        .add_service(health_service)
        .add_service(ObtenerEventoServer::new(event))
        .add_service(ListarEventosServer::new(list))
        .serve(addr)
        .await?;

    Ok(())
}