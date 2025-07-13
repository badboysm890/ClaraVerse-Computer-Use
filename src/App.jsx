import { useState, useEffect } from 'react'
import React from 'react' // Added for React.useRef

// Recording Player Component
const RecordingPlayer = ({ recording, onClose }) => {
  const [currentEventIndex, setCurrentEventIndex] = useState(0)
  const [isPlaying, setIsPlaying] = useState(false)
  const [playbackSpeed, setPlaybackSpeed] = useState(1)
  const [lastKnownPosition, setLastKnownPosition] = useState(null)

  const events = recording?.events || []
  const currentEvent = events[currentEventIndex]

  // Calculate relative timestamps for timeline
  const startTime = recording?.start_time || 0
  const endTime = recording?.end_time || 0
  const duration = endTime - startTime

  // Get cursor position for current event (without side effects)
  const getCursorPosition = (event) => {
    if (event?.position) {
      return { x: event.position.x, y: event.position.y }
    }
    // Return last known position if current event has no position
    return lastKnownPosition
  }

  // Get screen dimensions from the first screenshot event
  const getScreenDimensions = () => {
    const screenshotEvent = events.find(event => event.image_base64 && event.width && event.height)
    if (screenshotEvent) {
      return { width: screenshotEvent.width, height: screenshotEvent.height }
    }
    // Default to common resolution if not found
    return { width: 1920, height: 1080 }
  }

  const screenDimensions = getScreenDimensions()
  const cursorPosition = getCursorPosition(currentEvent)

  // Initialize last known position from first event with position data
  useEffect(() => {
    if (!lastKnownPosition && events.length > 0) {
      const firstEventWithPosition = events.find(event => event.position)
      if (firstEventWithPosition) {
        setLastKnownPosition({ 
          x: firstEventWithPosition.position.x, 
          y: firstEventWithPosition.position.y 
        })
      }
    }
  }, [events, lastKnownPosition])

  // Update last known position when current event changes and has position data
  useEffect(() => {
    if (currentEvent?.position) {
      setLastKnownPosition({ 
        x: currentEvent.position.x, 
        y: currentEvent.position.y 
      })
    }
  }, [currentEvent])

  const getEventTime = (event) => {
    const timestamp = event.metadata?.timestamp || event.timestamp || 0
    return timestamp - startTime
  }

  const formatTime = (ms) => {
    const seconds = Math.floor(ms / 1000)
    const minutes = Math.floor(seconds / 60)
    const remainingSeconds = seconds % 60
    return `${minutes}:${remainingSeconds.toString().padStart(2, '0')}`
  }

  const getEventDescription = (event) => {
    switch (event.action || event.event_type) {
      case 'Copy':
        return `Copied text: "${event.content?.substring(0, 50)}${event.content?.length > 50 ? '...' : ''}"`
      case 'Click':
        return `Clicked ${event.button || 'Left'} button at (${event.position?.x}, ${event.position?.y})`
      case 'Move':
        return `Mouse moved to (${event.position?.x}, ${event.position?.y})`
      case 'AppSwitch':
        return `Switched to application: ${event.to_application || 'Unknown'}`
      default:
        return `${event.action || event.event_type || 'Unknown action'}`
    }
  }

  const getEventIcon = (event) => {
    switch (event.action || event.event_type) {
      case 'Copy':
        return (
          <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
          </svg>
        )
      case 'Click':
        return (
          <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 15l-2 5L9 9l11 4-5 2zm0 0l5 5M7.188 2.239l.777 2.897M5.136 7.965l-2.898-.777M13.95 4.05l-2.122 2.122m-5.657 5.656l-2.12 2.122" />
          </svg>
        )
      case 'Move':
        return (
          <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16l-4-4m0 0l4-4m-4 4h18" />
          </svg>
        )
      default:
        return (
          <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 10V3L4 14h7v7l9-11h-7z" />
          </svg>
        )
    }
  }

  const handleSeek = (eventIndex) => {
    setCurrentEventIndex(eventIndex)
    setIsPlaying(false)
  }

  const handlePlayPause = () => {
    setIsPlaying(!isPlaying)
  }

  const handleNext = () => {
    if (currentEventIndex < events.length - 1) {
      setCurrentEventIndex(currentEventIndex + 1)
    }
  }

  const handlePrevious = () => {
    if (currentEventIndex > 0) {
      setCurrentEventIndex(currentEventIndex - 1)
    }
  }

  // Auto-play functionality
  useEffect(() => {
    if (isPlaying && currentEventIndex < events.length - 1) {
      const currentTime = getEventTime(events[currentEventIndex])
      const nextTime = getEventTime(events[currentEventIndex + 1])
      const delay = (nextTime - currentTime) / playbackSpeed

      const timer = setTimeout(() => {
        setCurrentEventIndex(currentEventIndex + 1)
      }, Math.max(100, delay)) // Minimum 100ms delay

      return () => clearTimeout(timer)
    } else if (isPlaying && currentEventIndex >= events.length - 1) {
      setIsPlaying(false)
    }
  }, [isPlaying, currentEventIndex, events, playbackSpeed])

  // Cursor component
  const Cursor = ({ position, isClick, containerRef }) => {
    if (!position || !containerRef) return null

    const container = containerRef.current
    if (!container) return null

    const containerRect = container.getBoundingClientRect()
    const scaleX = containerRect.width / screenDimensions.width
    const scaleY = containerRect.height / screenDimensions.height

    const scaledX = position.x * scaleX
    const scaledY = position.y * scaleY

    return (
      <div
        className={`absolute pointer-events-none z-10 transition-all duration-200 ${
          isClick ? 'animate-ping' : ''
        }`}
        style={{
          left: `${scaledX}px`,
          top: `${scaledY}px`,
          transform: 'translate(-50%, -50%)'
        }}
      >
        {/* Cursor pointer */}
        <div className="relative">
          <svg
            width="20"
            height="20"
            viewBox="0 0 20 20"
            className={`drop-shadow-lg ${isClick ? 'scale-125' : ''} transition-transform duration-200`}
          >
            <path
              d="M0 0L0 14L4 10L7 17L9 16L6 9L12 9L0 0Z"
              fill="white"
              stroke="black"
              strokeWidth="1"
            />
          </svg>
          {isClick && (
            <div className="absolute -top-1 -left-1 w-6 h-6 border-2 border-red-500 rounded-full animate-ping"></div>
          )}
        </div>
      </div>
    )
  }

  const imageContainerRef = React.useRef(null)

  return (
    <div className="bg-white rounded-lg shadow-lg p-6 max-w-7xl mx-auto">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold text-gray-800">
          Recording Player - {recording?.name || 'Unknown Recording'}
        </h1>
        <button
          onClick={onClose}
          className="text-gray-500 hover:text-gray-700 transition-colors duration-200"
        >
          <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Main Video/Screenshot Area */}
        <div className="lg:col-span-2">
          <div className="bg-gray-900 rounded-lg p-4 mb-4">
            <div 
              ref={imageContainerRef}
              className="aspect-video bg-gray-800 rounded flex items-center justify-center relative overflow-hidden"
            >
              {currentEvent?.image_base64 ? (
                <>
                  <img
                    src={`data:image/${currentEvent.image_format || 'png'};base64,${currentEvent.image_base64}`}
                    alt={`Screenshot at ${formatTime(getEventTime(currentEvent))}`}
                    className="max-w-full max-h-full object-contain rounded"
                  />
                  {/* Always show cursor on screenshots */}
                  <Cursor 
                    position={cursorPosition} 
                    isClick={currentEvent?.event_type === 'Click'}
                    containerRef={imageContainerRef}
                  />
                </>
              ) : (
                <div className="w-full h-full relative">
                  <div className="text-gray-400 text-center absolute inset-0 flex items-center justify-center">
                    <div>
                      <svg className="w-16 h-16 mx-auto mb-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
                      </svg>
                      <p>No screenshot available</p>
                      {cursorPosition && (
                        <p className="text-xs mt-2">
                          Cursor at ({cursorPosition.x}, {cursorPosition.y})
                        </p>
                      )}
                    </div>
                  </div>
                  {/* Virtual screen with cursor for events without screenshots - always show cursor */}
                  <div className="absolute inset-0 bg-black bg-opacity-20 rounded">
                    <Cursor 
                      position={cursorPosition} 
                      isClick={currentEvent?.event_type === 'Click'}
                      containerRef={imageContainerRef}
                    />
                  </div>
                </div>
              )}
            </div>
          </div>

          {/* Controls */}
          <div className="bg-gray-50 rounded-lg p-4">
            <div className="flex items-center justify-between mb-4">
              <div className="flex items-center space-x-2">
                <button
                  onClick={handlePrevious}
                  disabled={currentEventIndex === 0}
                  className="p-2 rounded-full bg-gray-200 hover:bg-gray-300 disabled:opacity-50 disabled:cursor-not-allowed transition-colors duration-200"
                >
                  <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 19l-7-7 7-7" />
                  </svg>
                </button>
                
                <button
                  onClick={handlePlayPause}
                  className="p-3 rounded-full bg-blue-500 hover:bg-blue-600 text-white transition-colors duration-200"
                >
                  {isPlaying ? (
                    <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 9v6m4-6v6m7-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  ) : (
                    <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.828 14.828a4 4 0 01-5.656 0M9 10h1m4 0h1m-6 4h.01M19 10a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  )}
                </button>
                
                <button
                  onClick={handleNext}
                  disabled={currentEventIndex === events.length - 1}
                  className="p-2 rounded-full bg-gray-200 hover:bg-gray-300 disabled:opacity-50 disabled:cursor-not-allowed transition-colors duration-200"
                >
                  <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
                  </svg>
                </button>
              </div>

              <div className="flex items-center space-x-2">
                <span className="text-sm text-gray-600">Speed:</span>
                <select
                  value={playbackSpeed}
                  onChange={(e) => setPlaybackSpeed(Number(e.target.value))}
                  className="px-2 py-1 border border-gray-300 rounded text-sm"
                >
                  <option value={0.5}>0.5x</option>
                  <option value={1}>1x</option>
                  <option value={1.5}>1.5x</option>
                  <option value={2}>2x</option>
                </select>
              </div>
            </div>

            {/* Timeline */}
            <div className="mb-4">
              <div className="flex items-center justify-between text-sm text-gray-600 mb-2">
                <span>{formatTime(getEventTime(currentEvent))}</span>
                <span>Event {currentEventIndex + 1} of {events.length}</span>
                <span>{formatTime(duration)}</span>
              </div>
              <div className="w-full bg-gray-200 rounded-full h-2">
                <div
                  className="bg-blue-500 h-2 rounded-full transition-all duration-300"
                  style={{ width: `${((currentEventIndex + 1) / events.length) * 100}%` }}
                ></div>
              </div>
            </div>

            {/* Current Event Description */}
            <div className="bg-white rounded-lg p-4">
              <div className="flex items-center space-x-2 mb-2">
                <div className="text-blue-500">
                  {getEventIcon(currentEvent)}
                </div>
                <h3 className="font-semibold text-gray-800">
                  {currentEvent?.action || currentEvent?.event_type || 'Unknown Event'}
                </h3>
                <span className="text-sm text-gray-500">
                  {formatTime(getEventTime(currentEvent))}
                </span>
              </div>
              <p className="text-gray-600 text-sm">
                {getEventDescription(currentEvent)}
              </p>
              {currentEvent?.position && (
                <p className="text-xs text-gray-500 mt-1">
                  Position: ({currentEvent.position.x}, {currentEvent.position.y})
                </p>
              )}
              {currentEvent?.metadata?.ui_element && (
                <div className="mt-2 p-2 bg-gray-50 rounded text-xs">
                  <p className="font-medium text-gray-700">UI Element:</p>
                  <p className="text-gray-600">
                    {currentEvent.metadata.ui_element.application_name} - {currentEvent.metadata.ui_element.window_title}
                  </p>
                </div>
              )}
            </div>
          </div>
        </div>

        {/* Events Timeline Sidebar */}
        <div className="lg:col-span-1">
          <div className="bg-gray-50 rounded-lg p-4">
            <h3 className="font-semibold text-gray-800 mb-4">Events Timeline</h3>
            <div className="space-y-2 max-h-96 overflow-y-auto">
              {events.map((event, index) => (
                <div
                  key={index}
                  onClick={() => handleSeek(index)}
                  className={`p-3 rounded-lg cursor-pointer transition-colors duration-200 ${
                    index === currentEventIndex
                      ? 'bg-blue-50 border-2 border-blue-200'
                      : 'bg-white hover:bg-gray-50'
                  }`}
                >
                  <div className="flex items-center space-x-2 mb-1">
                    <div className={`text-xs ${index === currentEventIndex ? 'text-blue-600' : 'text-gray-500'}`}>
                      {getEventIcon(event)}
                    </div>
                    <span className="text-sm font-medium text-gray-800">
                      {event.action || event.event_type}
                    </span>
                    <span className="text-xs text-gray-500 ml-auto">
                      {formatTime(getEventTime(event))}
                    </span>
                  </div>
                  <p className="text-xs text-gray-600 truncate">
                    {getEventDescription(event)}
                  </p>
                  {event.position && (
                    <p className="text-xs text-gray-400 mt-1">
                      ({event.position.x}, {event.position.y})
                    </p>
                  )}
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

function App() {
  const [isRecording, setIsRecording] = useState(false)
  const [recordings, setRecordings] = useState([])
  const [currentRecording, setCurrentRecording] = useState(null)
  const [selectedRecording, setSelectedRecording] = useState(null)
  const [recordingData, setRecordingData] = useState(null)
  const [showPlayer, setShowPlayer] = useState(false)

  // IndexedDB functions
  const initDB = async () => {
    return new Promise((resolve, reject) => {
      const request = indexedDB.open('ClaraObserver', 1)
      
      request.onerror = () => reject(request.error)
      request.onsuccess = () => resolve(request.result)
      
      request.onupgradeneeded = (event) => {
        const db = event.target.result
        if (!db.objectStoreNames.contains('recordings')) {
          const store = db.createObjectStore('recordings', { keyPath: 'id', autoIncrement: true })
          store.createIndex('timestamp', 'timestamp', { unique: false })
        }
      }
    })
  }

  const saveRecording = async (recordingData) => {
    const db = await initDB()
    const transaction = db.transaction(['recordings'], 'readwrite')
    const store = transaction.objectStore('recordings')
    
    const recording = {
      ...recordingData,
      timestamp: new Date().toISOString(),
      name: `Recording ${recordings.length + 1}`
    }
    
    return new Promise((resolve, reject) => {
      const request = store.add(recording)
      request.onsuccess = () => {
        resolve(recording)
        loadRecordings()
      }
      request.onerror = () => reject(request.error)
    })
  }

  const loadRecordings = async () => {
    try {
      // First try to load from API
      const response = await fetch('http://localhost:3000/api/v1/recordings')
      if (response.ok) {
        const apiRecordings = await response.json()
        // Ensure apiRecordings is an array
        if (Array.isArray(apiRecordings)) {
          setRecordings(apiRecordings)
        } else if (apiRecordings && typeof apiRecordings === 'object') {
          // If it's an object with a recordings property
          setRecordings(apiRecordings.recordings || [])
        } else {
          setRecordings([])
        }
      } else {
        // Fallback to IndexedDB
        const db = await initDB()
        const transaction = db.transaction(['recordings'], 'readonly')
        const store = transaction.objectStore('recordings')
        
        const request = store.getAll()
        request.onsuccess = () => {
          setRecordings(request.result || [])
        }
      }
    } catch (error) {
      console.error('Failed to load recordings:', error)
      // Fallback to IndexedDB
      try {
        const db = await initDB()
        const transaction = db.transaction(['recordings'], 'readonly')
        const store = transaction.objectStore('recordings')
        
        const request = store.getAll()
        request.onsuccess = () => {
          setRecordings(request.result || [])
        }
      } catch (dbError) {
        console.error('Failed to load from IndexedDB:', dbError)
        setRecordings([]) // Ensure recordings is always an array
      }
    }
  }

  // API functions
  const startRecording = async () => {
    try {
      const response = await fetch('http://localhost:3000/api/v1/recording/start', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        }
      })
      
      if (response.ok) {
        setIsRecording(true)
        setCurrentRecording({ startTime: new Date().toISOString() })
        setSelectedRecording(null)
        setRecordingData(null)
        setShowPlayer(false)
      }
    } catch (error) {
      console.error('Failed to start recording:', error)
    }
  }

  const stopRecording = async () => {
    try {
      const response = await fetch('http://localhost:3000/api/v1/recording/stop', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        }
      })
      
      if (response.ok) {
        const recordingData = await response.json()
        await saveRecording(recordingData)
        setIsRecording(false)
        setCurrentRecording(null)
        setRecordingData(recordingData)
        setShowPlayer(false)
      }
    } catch (error) {
      console.error('Failed to stop recording:', error)
    }
  }

  const handleRecordingClick = async (recording) => {
    try {
      // If recording has a filename, fetch the full data from API
      if (recording.filename) {
        const response = await fetch(`http://localhost:3000/api/v1/recordings/${recording.filename}`)
        if (response.ok) {
          const fullRecording = await response.json()
          setSelectedRecording({ ...recording, ...fullRecording })
          setRecordingData({ ...recording, ...fullRecording })
          setShowPlayer(true)
        }
      } else {
        // Use the recording data directly
        setSelectedRecording(recording)
        setRecordingData(recording)
        setShowPlayer(true)
      }
    } catch (error) {
      console.error('Failed to load recording details:', error)
      // Fallback to showing available data
      setSelectedRecording(recording)
      setRecordingData(recording)
      setShowPlayer(false)
    }
  }

  const checkRecordingStatus = async () => {
    try {
      const response = await fetch('http://localhost:3000/api/v1/recording/status')
      if (response.ok) {
        const status = await response.json()
        setIsRecording(status.recording)
        if (status.recording && status.session) {
          setCurrentRecording({ startTime: status.session.startTime || new Date().toISOString() })
        }
      }
    } catch (error) {
      console.error('Failed to check recording status:', error)
    }
  }

  useEffect(() => {
    loadRecordings()
    checkRecordingStatus()
  }, [])

  // Show Recording Player
  if (showPlayer && (selectedRecording || recordingData)) {
    return (
      <div className="min-h-screen bg-gray-50 p-8">
        <RecordingPlayer
          recording={selectedRecording || recordingData}
          onClose={() => {
            setShowPlayer(false)
            setSelectedRecording(null)
            setRecordingData(null)
          }}
        />
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-gray-50 flex">
      {/* Sidebar - Always Expanded */}
      <div className="w-80 bg-white shadow-lg">
        <div className="p-4 border-b border-gray-200">
          <h2 className="font-bold text-lg text-gray-800">
            Clara Observer
          </h2>
        </div>
        
        <div className="p-4">
          <div className="space-y-2">
            <h3 className="text-sm font-medium text-gray-600 mb-4">
              Recordings ({Array.isArray(recordings) ? recordings.length : 0})
            </h3>
            
            {!Array.isArray(recordings) || recordings.length === 0 ? (
              <div className="text-center py-8 text-gray-500">
                <p className="text-sm">No recordings found</p>
                <p className="text-xs mt-2">Start a new recording to see it here</p>
              </div>
            ) : (
              recordings.map((recording, index) => (
                <div
                  key={recording.id || index}
                  onClick={() => handleRecordingClick(recording)}
                  className={`p-3 rounded-lg cursor-pointer transition-colors duration-200 ${
                    selectedRecording?.id === recording.id 
                      ? 'bg-blue-50 border-2 border-blue-200' 
                      : 'bg-gray-50 hover:bg-gray-100'
                  }`}
                >
                  <div className="text-sm font-medium text-gray-800">
                    {recording.name || `Recording ${index + 1}`}
                  </div>
                  <div className="text-xs text-gray-500 mt-1">
                    {recording.timestamp 
                      ? new Date(recording.timestamp).toLocaleString()
                      : 'Unknown date'
                    }
                  </div>
                  {recording.duration && (
                    <div className="text-xs text-blue-600 mt-1">
                      Duration: {recording.duration}
                    </div>
                  )}
                  {recording.filename && (
                    <div className="text-xs text-green-600 mt-1">
                      📁 {recording.filename}
                    </div>
                  )}
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="flex-1 p-8">
        <div className="max-w-6xl mx-auto">
          {!selectedRecording && !isRecording && !recordingData && (
            <div className="bg-white rounded-lg shadow-lg p-8">
              <h1 className="text-3xl font-bold text-gray-800 mb-8">
                Clara Observer
              </h1>
              
              <div className="text-center py-12">
                <div className="w-24 h-24 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-6">
                  <svg className="w-12 h-12 text-blue-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" />
                  </svg>
                </div>
                <h2 className="text-2xl font-semibold text-gray-800 mb-4">
                  Ready to Record
                </h2>
                <p className="text-gray-600 mb-8">
                  Click the button below to start capturing your session, or select a previous recording from the sidebar to watch it.
                </p>
                <button
                  onClick={startRecording}
                  className="bg-blue-500 hover:bg-blue-600 text-white font-semibold py-3 px-8 rounded-lg transition-colors duration-200 inline-flex items-center gap-2"
                >
                  <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.828 14.828a4 4 0 01-5.656 0M9 10h1m4 0h1m-6 4h.01M19 10a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  Start Recording
                </button>
              </div>
            </div>
          )}

          {isRecording && (
            <div className="bg-white rounded-lg shadow-lg p-8">
              <h1 className="text-3xl font-bold text-gray-800 mb-8">
                Clara Observer
              </h1>
              
              <div className="text-center py-12">
                <div className="w-24 h-24 bg-red-100 rounded-full flex items-center justify-center mx-auto mb-6">
                  <div className="w-8 h-8 bg-red-500 rounded-full animate-pulse"></div>
                </div>
                <h2 className="text-2xl font-semibold text-gray-800 mb-4">
                  Recording in Progress
                </h2>
                <p className="text-gray-600 mb-8">
                  Go ahead and perform the tasks you want to record. Come back here when you're done to stop the recording.
                </p>
                <div className="flex items-center justify-center gap-4 mb-8">
                  <div className="text-sm text-gray-500">
                    Started: {new Date(currentRecording?.startTime).toLocaleTimeString()}
                  </div>
                </div>
                <button
                  onClick={stopRecording}
                  className="bg-red-500 hover:bg-red-600 text-white font-semibold py-3 px-8 rounded-lg transition-colors duration-200 inline-flex items-center gap-2"
                >
                  <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 10h6v4H9z" />
                  </svg>
                  Stop Recording
                </button>
              </div>
            </div>
          )}

          {(selectedRecording || recordingData) && !isRecording && !showPlayer && (
            <div className="bg-white rounded-lg shadow-lg p-8">
              <div className="flex items-center justify-between mb-6">
                <h1 className="text-3xl font-bold text-gray-800">
                  {selectedRecording?.name || 'Latest Recording'}
                </h1>
                <div className="flex items-center space-x-2">
                  <button
                    onClick={() => setShowPlayer(true)}
                    className="bg-blue-500 hover:bg-blue-600 text-white font-semibold py-2 px-4 rounded-lg transition-colors duration-200 inline-flex items-center gap-2"
                  >
                    <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.828 14.828a4 4 0 01-5.656 0M9 10h1m4 0h1m-6 4h.01M19 10a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                    Play Recording
                  </button>
                  <button
                    onClick={() => {
                      setSelectedRecording(null)
                      setRecordingData(null)
                    }}
                    className="text-gray-500 hover:text-gray-700 transition-colors duration-200"
                  >
                    <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                    </svg>
                  </button>
                </div>
              </div>
              
              <div className="mb-6">
                <h3 className="text-lg font-semibold text-gray-700 mb-2">Recording Details</h3>
                <div className="bg-gray-50 rounded-lg p-4">
                  <div className="grid grid-cols-2 gap-4 text-sm">
                    <div>
                      <span className="font-medium text-gray-600">Date:</span>
                      <span className="ml-2 text-gray-800">
                        {(selectedRecording || recordingData)?.timestamp 
                          ? new Date((selectedRecording || recordingData).timestamp).toLocaleString()
                          : 'Unknown'
                        }
                      </span>
                    </div>
                    <div>
                      <span className="font-medium text-gray-600">Events:</span>
                      <span className="ml-2 text-gray-800">
                        {(selectedRecording || recordingData)?.events?.length || 0}
                      </span>
                    </div>
                  </div>
                </div>
              </div>

              <div>
                <h3 className="text-lg font-semibold text-gray-700 mb-2">Recording Data (JSON)</h3>
                <div className="bg-gray-900 rounded-lg p-4 overflow-auto max-h-96">
                  <pre className="text-green-400 text-sm font-mono whitespace-pre-wrap">
                    {JSON.stringify(selectedRecording || recordingData, null, 2)}
                  </pre>
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

export default App
