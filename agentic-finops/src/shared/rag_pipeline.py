"""
RAG (Retrieval-Augmented Generation) pipeline for the Agentic FinOps Platform.
"""

import json
import pickle
from io import BytesIO
from typing import List, Dict, Any, Optional, Tuple
import numpy as np
import faiss
from sentence_transformers import SentenceTransformer

try:
    from .aws_clients import aws_clients
    from .config import Config
    from .logging_config import setup_logging
except ImportError:
    # For local testing
    from aws_clients import aws_clients
    from config import Config
    from logging_config import setup_logging

logger = setup_logging("rag_pipeline")


class DocumentChunker:
    """Utility for chunking documents into smaller pieces."""
    
    def __init__(self, chunk_size: int = 512, overlap: int = 50):
        self.chunk_size = chunk_size
        self.overlap = overlap
    
    def chunk_text(self, text: str, metadata: Dict[str, Any] = None) -> List[Dict[str, Any]]:
        """Chunk text into overlapping segments."""
        if not text.strip():
            return []
        
        chunks = []
        words = text.split()
        
        for i in range(0, len(words), self.chunk_size - self.overlap):
            chunk_words = words[i:i + self.chunk_size]
            chunk_text = ' '.join(chunk_words)
            
            chunk = {
                'text': chunk_text,
                'chunk_index': len(chunks),
                'start_word': i,
                'end_word': min(i + self.chunk_size, len(words)),
                'metadata': metadata or {}
            }
            chunks.append(chunk)
            
            # Break if we've reached the end
            if i + self.chunk_size >= len(words):
                break
        
        return chunks
    
    def chunk_document(self, document: Dict[str, Any]) -> List[Dict[str, Any]]:
        """Chunk a document with metadata preservation."""
        content = document.get('content', '')
        metadata = {
            'document_id': document.get('document_id'),
            'title': document.get('title'),
            'document_type': document.get('document_type'),
            'tags': document.get('tags', [])
        }
        
        chunks = self.chunk_text(content, metadata)
        
        # Add document-level metadata to each chunk
        for chunk in chunks:
            chunk['document_id'] = document.get('document_id')
            chunk['document_title'] = document.get('title')
        
        return chunks


class EmbeddingInterface:
    """Interface for generating embeddings with different models."""
    
    def __init__(self, model_name: str = None):
        self.model_name = model_name or Config.EMBEDDING_MODEL
        self._model = None
    
    @property
    def model(self):
        """Lazy load the embedding model."""
        if self._model is None:
            logger.info(f"Loading embedding model: {self.model_name}")
            self._model = SentenceTransformer(self.model_name)
        return self._model
    
    def encode_texts(self, texts: List[str]) -> np.ndarray:
        """Encode a list of texts into embeddings."""
        if not texts:
            return np.array([])
        
        logger.info(f"Encoding {len(texts)} texts")
        embeddings = self.model.encode(texts, convert_to_numpy=True)
        return embeddings
    
    def encode_text(self, text: str) -> np.ndarray:
        """Encode a single text into embedding."""
        return self.encode_texts([text])[0]
    
    def get_embedding_dimension(self) -> int:
        """Get the dimension of embeddings from this model."""
        # Encode a dummy text to get dimension
        dummy_embedding = self.encode_text("dummy")
        return dummy_embedding.shape[0]


class FAISSVectorStore:
    """FAISS-based vector store with S3 persistence."""
    
    def __init__(self, index_name: str, embedding_dim: int = None):
        self.index_name = index_name
        self.embedding_dim = embedding_dim
        self.s3_client = aws_clients.get_s3_client()
        self.bucket = Config.VECTOR_STORE_BUCKET
        self.prefix = Config.VECTOR_STORE_PREFIX
        
        self.index: Optional[faiss.Index] = None
        self.documents: List[Dict[str, Any]] = []
        self.embeddings: Optional[np.ndarray] = None
    
    def _get_s3_key(self, suffix: str) -> str:
        """Get S3 key for storing index components."""
        return f"{self.prefix}{self.index_name}/{suffix}"
    
    def create_index(self, embedding_dim: int) -> None:
        """Create a new FAISS index."""
        self.embedding_dim = embedding_dim
        # Use IndexFlatIP for cosine similarity (after normalization)
        self.index = faiss.IndexFlatIP(embedding_dim)
        self.documents = []
        self.embeddings = None
        
        logger.info(f"Created new FAISS index with dimension {embedding_dim}")
    
    def add_documents(self, documents: List[Dict[str, Any]], embeddings: np.ndarray) -> None:
        """Add documents and their embeddings to the index."""
        if self.index is None:
            self.create_index(embeddings.shape[1])
        
        # Normalize embeddings for cosine similarity
        normalized_embeddings = embeddings / np.linalg.norm(embeddings, axis=1, keepdims=True)
        
        # Add to FAISS index
        self.index.add(normalized_embeddings.astype(np.float32))
        
        # Store documents and embeddings
        self.documents.extend(documents)
        
        if self.embeddings is None:
            self.embeddings = normalized_embeddings
        else:
            self.embeddings = np.vstack([self.embeddings, normalized_embeddings])
        
        logger.info(f"Added {len(documents)} documents to index. Total: {len(self.documents)}")
    
    def search(self, query_embedding: np.ndarray, k: int = 5, 
              score_threshold: float = 0.0) -> List[Tuple[Dict[str, Any], float]]:
        """Search for similar documents."""
        if self.index is None or len(self.documents) == 0:
            return []
        
        # Normalize query embedding
        query_embedding = query_embedding / np.linalg.norm(query_embedding)
        query_embedding = query_embedding.reshape(1, -1).astype(np.float32)
        
        # Search
        scores, indices = self.index.search(query_embedding, min(k, len(self.documents)))
        
        results = []
        for score, idx in zip(scores[0], indices[0]):
            if idx >= 0 and score >= score_threshold:  # Valid index and above threshold
                results.append((self.documents[idx], float(score)))
        
        return results
    
    def save_to_s3(self) -> bool:
        """Save the index and documents to S3."""
        try:
            if self.index is None:
                logger.warning("No index to save")
                return False
            
            # Save FAISS index
            index_buffer = BytesIO()
            faiss.write_index(self.index, faiss.PyCallbackIOWriter(index_buffer.write))
            index_buffer.seek(0)
            
            self.s3_client.put_object(
                Bucket=self.bucket,
                Key=self._get_s3_key("index.faiss"),
                Body=index_buffer.getvalue()
            )
            
            # Save documents metadata
            documents_data = {
                'documents': self.documents,
                'embedding_dim': self.embedding_dim
            }
            
            self.s3_client.put_object(
                Bucket=self.bucket,
                Key=self._get_s3_key("documents.json"),
                Body=json.dumps(documents_data, default=str)
            )
            
            # Save embeddings
            if self.embeddings is not None:
                embeddings_buffer = BytesIO()
                np.save(embeddings_buffer, self.embeddings)
                embeddings_buffer.seek(0)
                
                self.s3_client.put_object(
                    Bucket=self.bucket,
                    Key=self._get_s3_key("embeddings.npy"),
                    Body=embeddings_buffer.getvalue()
                )
            
            logger.info(f"Saved index {self.index_name} to S3")
            return True
            
        except Exception as e:
            logger.error(f"Failed to save index to S3: {e}")
            return False
    
    def load_from_s3(self) -> bool:
        """Load the index and documents from S3."""
        try:
            # Load FAISS index
            index_response = self.s3_client.get_object(
                Bucket=self.bucket,
                Key=self._get_s3_key("index.faiss")
            )
            index_buffer = BytesIO(index_response['Body'].read())
            self.index = faiss.read_index(faiss.PyCallbackIOReader(index_buffer.read))
            
            # Load documents metadata
            documents_response = self.s3_client.get_object(
                Bucket=self.bucket,
                Key=self._get_s3_key("documents.json")
            )
            documents_data = json.loads(documents_response['Body'].read())
            self.documents = documents_data['documents']
            self.embedding_dim = documents_data['embedding_dim']
            
            # Load embeddings
            try:
                embeddings_response = self.s3_client.get_object(
                    Bucket=self.bucket,
                    Key=self._get_s3_key("embeddings.npy")
                )
                embeddings_buffer = BytesIO(embeddings_response['Body'].read())
                embeddings_buffer.seek(0)
                self.embeddings = np.load(embeddings_buffer)
            except:
                logger.warning("Could not load embeddings from S3")
                self.embeddings = None
            
            logger.info(f"Loaded index {self.index_name} from S3 with {len(self.documents)} documents")
            return True
            
        except Exception as e:
            logger.error(f"Failed to load index from S3: {e}")
            return False
    
    def get_stats(self) -> Dict[str, Any]:
        """Get statistics about the vector store."""
        return {
            'index_name': self.index_name,
            'total_documents': len(self.documents),
            'embedding_dimension': self.embedding_dim,
            'index_size': self.index.ntotal if self.index else 0
        }


class RAGPipeline:
    """Complete RAG pipeline for knowledge retrieval."""
    
    def __init__(self, index_name: str = "finops_knowledge"):
        self.index_name = index_name
        self.chunker = DocumentChunker()
        self.embedder = EmbeddingInterface()
        self.vector_store = FAISSVectorStore(index_name)
        
        # Try to load existing index
        self.vector_store.load_from_s3()
    
    def add_documents(self, documents: List[Dict[str, Any]]) -> bool:
        """Add documents to the knowledge base."""
        try:
            all_chunks = []
            
            # Chunk all documents
            for doc in documents:
                chunks = self.chunker.chunk_document(doc)
                all_chunks.extend(chunks)
            
            if not all_chunks:
                logger.warning("No chunks generated from documents")
                return False
            
            # Generate embeddings
            chunk_texts = [chunk['text'] for chunk in all_chunks]
            embeddings = self.embedder.encode_texts(chunk_texts)
            
            # Add to vector store
            self.vector_store.add_documents(all_chunks, embeddings)
            
            # Save to S3
            return self.vector_store.save_to_s3()
            
        except Exception as e:
            logger.error(f"Failed to add documents: {e}")
            return False
    
    def retrieve_context(self, query: str, k: int = 5, 
                        score_threshold: float = 0.3) -> List[Dict[str, Any]]:
        """Retrieve relevant context for a query."""
        try:
            # Generate query embedding
            query_embedding = self.embedder.encode_text(query)
            
            # Search for similar documents
            results = self.vector_store.search(
                query_embedding, 
                k=k, 
                score_threshold=score_threshold
            )
            
            # Format results
            context_items = []
            for doc, score in results:
                context_items.append({
                    'text': doc['text'],
                    'score': score,
                    'document_id': doc.get('document_id'),
                    'document_title': doc.get('document_title'),
                    'chunk_index': doc.get('chunk_index'),
                    'metadata': doc.get('metadata', {})
                })
            
            logger.info(f"Retrieved {len(context_items)} context items for query")
            return context_items
            
        except Exception as e:
            logger.error(f"Failed to retrieve context: {e}")
            return []
    
    def get_pipeline_stats(self) -> Dict[str, Any]:
        """Get statistics about the RAG pipeline."""
        return {
            'vector_store_stats': self.vector_store.get_stats(),
            'embedding_model': self.embedder.model_name,
            'chunk_size': self.chunker.chunk_size,
            'chunk_overlap': self.chunker.overlap
        }