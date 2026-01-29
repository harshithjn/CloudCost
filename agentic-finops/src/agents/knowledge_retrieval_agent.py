"""
Knowledge Retrieval Agent - RAG-based context retrieval for FinOps decisions.
"""

import json
import uuid
from datetime import datetime
from typing import Dict, Any, List, Optional

try:
    from ..shared.config import Config
    from ..shared.logging_config import setup_logging, log_agent_execution, LogContext
    from ..shared.rag_pipeline import RAGPipeline
    from ..shared.aws_clients import aws_clients
except ImportError:
    # For local testing
    from shared.config import Config
    from shared.logging_config import setup_logging, log_agent_execution, LogContext
    from shared.rag_pipeline import RAGPipeline
    from shared.aws_clients import aws_clients

logger = setup_logging("knowledge_retrieval_agent")


class KnowledgeRetrievalAgent:
    """Agent responsible for retrieving relevant knowledge and context using RAG."""
    
    def __init__(self):
        self.agent_id = "knowledge_retrieval_agent"
        self.rag_pipeline = RAGPipeline("finops_knowledge")
        self.eventbridge = aws_clients.get_eventbridge_client()
    
    @log_agent_execution(logger)
    def retrieve_context(self, query: str, context_type: str = "general", 
                        max_results: int = 5) -> Dict[str, Any]:
        """Retrieve relevant context for a query using RAG."""
        
        correlation_id = str(uuid.uuid4())
        
        with LogContext(logger, correlation_id=correlation_id):
            logger.info(f"Retrieving context for query", extra={
                'query_length': len(query),
                'context_type': context_type,
                'max_results': max_results
            })
            
            # Enhance query based on context type
            enhanced_query = self._enhance_query(query, context_type)
            
            # Retrieve context using RAG pipeline
            context_items = self.rag_pipeline.retrieve_context(
                enhanced_query, 
                k=max_results,
                score_threshold=0.3
            )
            
            # Process and rank results
            processed_results = self._process_context_results(context_items, context_type)
            
            # Generate context summary
            context_summary = self._generate_context_summary(processed_results, query)
            
            result = {
                'retrieval_id': correlation_id,
                'query': query,
                'enhanced_query': enhanced_query,
                'context_type': context_type,
                'context_items': processed_results,
                'context_summary': context_summary,
                'total_results': len(processed_results),
                'pipeline_stats': self.rag_pipeline.get_pipeline_stats(),
                'retrieved_at': datetime.utcnow().isoformat(),
                'retrieved_by': self.agent_id
            }
            
            logger.info(f"Context retrieval completed", extra={
                'results_count': len(processed_results),
                'avg_relevance_score': sum(item['relevance_score'] for item in processed_results) / len(processed_results) if processed_results else 0
            })
            
            return result
    
    @log_agent_execution(logger)
    def add_knowledge_documents(self, documents: List[Dict[str, Any]]) -> Dict[str, Any]:
        """Add new documents to the knowledge base."""
        
        correlation_id = str(uuid.uuid4())
        
        with LogContext(logger, correlation_id=correlation_id):
            logger.info(f"Adding {len(documents)} documents to knowledge base")
            
            # Validate documents
            validated_docs = self._validate_documents(documents)
            
            # Add to RAG pipeline
            success = self.rag_pipeline.add_documents(validated_docs)
            
            result = {
                'operation_id': correlation_id,
                'documents_submitted': len(documents),
                'documents_processed': len(validated_docs),
                'success': success,
                'pipeline_stats': self.rag_pipeline.get_pipeline_stats(),
                'processed_at': datetime.utcnow().isoformat(),
                'processed_by': self.agent_id
            }
            
            if success:
                logger.info("Documents successfully added to knowledge base")
            else:
                logger.error("Failed to add documents to knowledge base")
            
            return result
    
    def _enhance_query(self, query: str, context_type: str) -> str:
        """Enhance query based on context type for better retrieval."""
        
        enhancements = {
            'cost_optimization': [
                'cost optimization', 'cost reduction', 'savings', 'efficiency'
            ],
            'incident_analysis': [
                'incident', 'root cause', 'troubleshooting', 'analysis'
            ],
            'best_practices': [
                'best practices', 'recommendations', 'guidelines', 'standards'
            ],
            'compliance': [
                'compliance', 'governance', 'policy', 'audit'
            ],
            'automation': [
                'automation', 'scripting', 'workflow', 'process'
            ]
        }
        
        enhancement_terms = enhancements.get(context_type, [])
        
        if enhancement_terms:
            # Add relevant terms to improve retrieval
            enhanced = f"{query} {' '.join(enhancement_terms[:2])}"
            logger.debug(f"Enhanced query from '{query}' to '{enhanced}'")
            return enhanced
        
        return query
    
    def _process_context_results(self, context_items: List[Dict[str, Any]], 
                               context_type: str) -> List[Dict[str, Any]]:
        """Process and enhance context results."""
        
        processed_results = []
        
        for item in context_items:
            # Calculate relevance score (combine similarity score with metadata)
            relevance_score = self._calculate_relevance_score(item, context_type)
            
            # Extract key information
            processed_item = {
                'content': item['text'],
                'relevance_score': relevance_score,
                'similarity_score': item['score'],
                'document_id': item.get('document_id'),
                'document_title': item.get('document_title'),
                'chunk_index': item.get('chunk_index'),
                'metadata': item.get('metadata', {}),
                'key_concepts': self._extract_key_concepts(item['text']),
                'content_type': self._classify_content_type(item['text']),
                'actionable_insights': self._extract_actionable_insights(item['text'])
            }
            
            processed_results.append(processed_item)
        
        # Sort by relevance score
        processed_results.sort(key=lambda x: x['relevance_score'], reverse=True)
        
        return processed_results
    
    def _calculate_relevance_score(self, item: Dict[str, Any], context_type: str) -> float:
        """Calculate relevance score combining similarity and metadata."""
        
        base_score = item['score']  # Similarity score from vector search
        
        # Boost score based on document metadata
        metadata = item.get('metadata', {})
        
        # Document type relevance
        doc_type_boost = 0.0
        doc_type = metadata.get('document_type', '')
        
        type_relevance = {
            'cost_optimization': ['optimization', 'cost', 'savings'],
            'incident_analysis': ['incident', 'troubleshooting', 'analysis'],
            'best_practices': ['best_practices', 'guidelines', 'standards'],
            'compliance': ['compliance', 'governance', 'policy'],
            'automation': ['automation', 'workflow', 'script']
        }
        
        relevant_types = type_relevance.get(context_type, [])
        if any(rt in doc_type.lower() for rt in relevant_types):
            doc_type_boost = 0.1
        
        # Recency boost (newer documents are more relevant)
        recency_boost = 0.0
        # In real implementation, would check document creation/update date
        
        # Tag relevance boost
        tag_boost = 0.0
        tags = metadata.get('tags', [])
        if tags and context_type in [tag.lower() for tag in tags]:
            tag_boost = 0.05
        
        final_score = min(1.0, base_score + doc_type_boost + recency_boost + tag_boost)
        return final_score
    
    def _extract_key_concepts(self, text: str) -> List[str]:
        """Extract key concepts from text (simplified implementation)."""
        
        # In a real implementation, would use NLP techniques
        # For now, use simple keyword extraction
        
        finops_keywords = [
            'cost optimization', 'rightsizing', 'reserved instances', 'spot instances',
            'auto scaling', 'lifecycle policies', 'tagging', 'budget alerts',
            'cost allocation', 'chargeback', 'showback', 'governance',
            'compliance', 'security', 'monitoring', 'automation'
        ]
        
        text_lower = text.lower()
        found_concepts = [kw for kw in finops_keywords if kw in text_lower]
        
        return found_concepts[:5]  # Return top 5 concepts
    
    def _classify_content_type(self, text: str) -> str:
        """Classify the type of content."""
        
        text_lower = text.lower()
        
        if any(word in text_lower for word in ['step', 'procedure', 'how to', 'guide']):
            return 'procedural'
        elif any(word in text_lower for word in ['policy', 'rule', 'compliance', 'governance']):
            return 'policy'
        elif any(word in text_lower for word in ['best practice', 'recommendation', 'should']):
            return 'best_practice'
        elif any(word in text_lower for word in ['incident', 'problem', 'issue', 'troubleshoot']):
            return 'troubleshooting'
        elif any(word in text_lower for word in ['cost', 'savings', 'optimization', 'efficiency']):
            return 'cost_optimization'
        else:
            return 'general'
    
    def _extract_actionable_insights(self, text: str) -> List[str]:
        """Extract actionable insights from text."""
        
        insights = []
        text_lower = text.lower()
        
        # Look for action-oriented sentences
        action_indicators = [
            'should', 'must', 'recommend', 'consider', 'implement',
            'configure', 'set up', 'enable', 'disable', 'optimize'
        ]
        
        sentences = text.split('.')
        for sentence in sentences:
            sentence = sentence.strip()
            if any(indicator in sentence.lower() for indicator in action_indicators):
                if len(sentence) > 20 and len(sentence) < 200:  # Reasonable length
                    insights.append(sentence)
        
        return insights[:3]  # Return top 3 insights
    
    def _generate_context_summary(self, context_items: List[Dict[str, Any]], 
                                query: str) -> Dict[str, Any]:
        """Generate a summary of the retrieved context."""
        
        if not context_items:
            return {
                'summary': 'No relevant context found for the query.',
                'key_themes': [],
                'actionable_items': [],
                'confidence': 0.0
            }
        
        # Extract key themes
        all_concepts = []
        all_insights = []
        
        for item in context_items:
            all_concepts.extend(item.get('key_concepts', []))
            all_insights.extend(item.get('actionable_insights', []))
        
        # Count concept frequency
        concept_counts = {}
        for concept in all_concepts:
            concept_counts[concept] = concept_counts.get(concept, 0) + 1
        
        # Get top themes
        key_themes = sorted(concept_counts.items(), key=lambda x: x[1], reverse=True)[:5]
        key_themes = [theme[0] for theme in key_themes]
        
        # Calculate confidence based on relevance scores
        avg_relevance = sum(item['relevance_score'] for item in context_items) / len(context_items)
        confidence = min(1.0, avg_relevance * 1.2)  # Boost confidence slightly
        
        summary_text = f"Found {len(context_items)} relevant documents addressing the query. "
        if key_themes:
            summary_text += f"Key themes include: {', '.join(key_themes[:3])}. "
        if all_insights:
            summary_text += f"Contains {len(all_insights)} actionable recommendations."
        
        return {
            'summary': summary_text,
            'key_themes': key_themes,
            'actionable_items': all_insights[:5],  # Top 5 actionable items
            'confidence': confidence,
            'document_types': list(set(item.get('content_type') for item in context_items)),
            'total_documents': len(context_items)
        }
    
    def _validate_documents(self, documents: List[Dict[str, Any]]) -> List[Dict[str, Any]]:
        """Validate and clean documents before adding to knowledge base."""
        
        validated = []
        
        for doc in documents:
            # Check required fields
            if not all(field in doc for field in ['document_id', 'title', 'content']):
                logger.warning(f"Skipping document missing required fields: {doc.get('document_id', 'unknown')}")
                continue
            
            # Check content length
            if len(doc['content'].strip()) < 50:
                logger.warning(f"Skipping document with insufficient content: {doc['document_id']}")
                continue
            
            # Clean and validate document
            cleaned_doc = {
                'document_id': str(doc['document_id']),
                'title': str(doc['title']).strip(),
                'content': str(doc['content']).strip(),
                'document_type': doc.get('document_type', 'general'),
                'tags': doc.get('tags', []),
                'metadata': doc.get('metadata', {}),
                'created_at': doc.get('created_at', datetime.utcnow()),
                'updated_at': doc.get('updated_at', datetime.utcnow())
            }
            
            validated.append(cleaned_doc)
        
        logger.info(f"Validated {len(validated)} out of {len(documents)} documents")
        return validated


def lambda_handler(event: Dict[str, Any], context: Any) -> Dict[str, Any]:
    """Lambda handler for Knowledge Retrieval Agent."""
    
    try:
        logger.info("Knowledge Retrieval Agent invoked")
        
        agent = KnowledgeRetrievalAgent()
        
        # Determine operation type
        operation = event.get('operation', 'retrieve')
        
        if operation == 'retrieve':
            # Retrieve context
            query = event.get('query')
            context_type = event.get('context_type', 'general')
            max_results = event.get('max_results', 5)
            
            if not query:
                return {
                    'statusCode': 400,
                    'body': json.dumps({'error': 'No query provided'})
                }
            
            result = agent.retrieve_context(query, context_type, max_results)
            
            response = {
                'statusCode': 200,
                'body': json.dumps(result, default=str)
            }
            
        elif operation == 'add_documents':
            # Add documents to knowledge base
            documents = event.get('documents', [])
            
            if not documents:
                return {
                    'statusCode': 400,
                    'body': json.dumps({'error': 'No documents provided'})
                }
            
            result = agent.add_knowledge_documents(documents)
            
            response = {
                'statusCode': 200,
                'body': json.dumps(result, default=str)
            }
            
        else:
            return {
                'statusCode': 400,
                'body': json.dumps({'error': f'Unknown operation: {operation}'})
            }
        
        logger.info("Knowledge Retrieval Agent completed successfully")
        return response
        
    except Exception as e:
        logger.error(f"Knowledge Retrieval Agent failed: {e}", exc_info=True)
        return {
            'statusCode': 500,
            'body': json.dumps({'error': str(e)})
        }