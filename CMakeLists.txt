cmake_minimum_required(VERSION 3.17)


project(MagicBetaClient LANGUAGES C)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON CACHE BOOL "" FORCE)


set(CMAKE_C_STANDARD 11)
set(CMAKE_C_EXTENSIONS ON)


option(USE_VENDORED_SDL3 "Use vendored SDL3" ON)
option(USE_VENDORED_MIXER "Use vendored SDL_Mixer" ON)
option(SANITIZE "Use ASAN, UBSAN, LEAKSAN" OFF)
option(ENABLE_LTO "Link-time optimization (slow link)" OFF)
option(TRACY_ENABLE "Enable Tracy profiler integration" OFF)

if (TRACY_ENABLE)
  enable_language(CXX)
  include(FetchContent)
  FetchContent_Declare(
    tracy
    GIT_REPOSITORY https://github.com/wolfpld/tracy.git
    GIT_TAG v0.15.0
    GIT_SHALLOW TRUE
    GIT_PROGRESS TRUE
  )
  FetchContent_MakeAvailable(tracy)
endif()


# disable formats we don't use to make the build faster and smaller. Also some of these don't work on all platforms so you'll need to do some experimentation.
set(SDLMIXER_VENDORED         OFF CACHE BOOL "" FORCE)
set(SDLMIXER_AIFF             OFF CACHE BOOL "" FORCE)
set(SDLMIXER_WAVE             OFF CACHE BOOL "" FORCE)
set(SDLMIXER_VOC              OFF CACHE BOOL "" FORCE)
set(SDLMIXER_AU               OFF CACHE BOOL "" FORCE)
set(SDLMIXER_FLAC             OFF CACHE BOOL "" FORCE)
set(SDLMIXER_GME              OFF CACHE BOOL "" FORCE)
set(SDLMIXER_MOD              OFF CACHE BOOL "" FORCE)
set(SDLMIXER_MP3              OFF CACHE BOOL "" FORCE)
set(SDLMIXER_MIDI             OFF CACHE BOOL "" FORCE)
set(SDLMIXER_OPUS             OFF CACHE BOOL "" FORCE)
set(SDLMIXER_WAVPACK          OFF CACHE BOOL "" FORCE)

# Enable built-in stb_vorbis for Ogg playback
set(SDLMIXER_VORBIS_STB        ON CACHE BOOL "" FORCE)
set(SDLMIXER_VORBIS_VORBISFILE OFF CACHE BOOL "" FORCE)
set(SDLMIXER_VORBIS_TREMOR     OFF CACHE BOOL "" FORCE)

set(SDLMIXER_SAMPLES          OFF CACHE BOOL "" FORCE)
set(SDLMIXER_INSTALL          OFF CACHE BOOL "" FORCE)


if (USE_VENDORED_SDL3)
set(BUILD_SHARED_LIBS OFF CACHE INTERNAL "") 
set(SDL_SHARED OFF CACHE BOOL "" FORCE)
set(SDL_STATIC ON CACHE BOOL "" FORCE)
endif()

# add sources
file(GLOB_RECURSE SOURCES CONFIGURE_DEPENDS ./transpiled/*.c ./c-src/*.c)
# create target
if(ANDROID)
  add_library(${PROJECT_NAME} SHARED ${SOURCES}) # android needs shared library.
  set_target_properties(MagicBetaClient PROPERTIES OUTPUT_NAME main)
else()
  add_executable(${PROJECT_NAME} ${SOURCES})
endif()

target_include_directories(${PROJECT_NAME} PUBLIC ./transpiled/ ./c-src/)

# Tracy is referenced by generated/C code (tracy/TracyC.h). When Tracy is
# disabled we provide a tiny no-op stub so builds don't require the Tracy
# sources; when enabled the real headers come from Tracy::TracyClient.
if (NOT TRACY_ENABLE)
  target_include_directories(${PROJECT_NAME} PUBLIC ./c-src/tracy_stub)
endif()

if (SANITIZE)
   target_compile_options(${PROJECT_NAME} PRIVATE -fsanitize=address,undefined)
   target_link_options(${PROJECT_NAME} PRIVATE -fsanitize=address,undefined)
endif()

if (CMAKE_BUILD_TYPE STREQUAL "Release" AND ENABLE_LTO AND NOT PSP)
  include(CheckIPOSupported)
  check_ipo_supported(RESULT lto_supported)
  if(lto_supported)
    set_property(TARGET ${PROJECT_NAME} PROPERTY INTERPROCEDURAL_OPTIMIZATION TRUE)
  endif()
endif()

#pretend to be OpenBSD for PSP
if (PSP)
  target_compile_definitions(${PROJECT_NAME} PRIVATE so_build_openbsd SO_PANIC_MODE=SO_PANIC_ABORT) 
endif()

if (USE_VENDORED_SDL3)
  add_subdirectory(vendored/SDL EXCLUDE_FROM_ALL)
else()
  find_package(SDL3 REQUIRED)
endif()

if (USE_VENDORED_MIXER)
  add_subdirectory(vendored/SDL_mixer EXCLUDE_FROM_ALL)
else()
  find_package(SDL3_mixer REQUIRED)
endif()

if(ANDROID)
    find_package(curl REQUIRED CONFIG)
    set(CURL_TARGET curl::curl_static c++_shared) # need this or boringSSL will not compile :D
else()
    find_package(CURL REQUIRED)
    set(CURL_TARGET CURL::libcurl)
endif()

set(GL_TARGET)
if (PSP)
find_package(OpenGL REQUIRED)
set(GL_TARGET OpenGL::GL)
endif()

target_link_libraries(${PROJECT_NAME} PRIVATE
    SDL3::SDL3
    SDL3_mixer::SDL3_mixer
    ${CURL_TARGET}
    ${GL_TARGET}
    m
    atomic
)

if (TRACY_ENABLE)
  target_link_libraries(${PROJECT_NAME} PRIVATE Tracy::TracyClient)
  target_compile_definitions(${PROJECT_NAME} PRIVATE TRACY_ENABLE)
endif()

# This is safe to set on all platforms. Otherwise your SDL app will
#  have a terminal window pop up with it on Windows.
set_property(TARGET ${PROJECT_NAME} PROPERTY WIN32_EXECUTABLE TRUE)

if(EMSCRIPTEN)
    set_property(TARGET ${PROJECT_NAME} PROPERTY SUFFIX ".html") # create html web page.
endif()

if (PSP)
  set(PSPDEV $ENV{PSPDEV})
  # make clangd happy
  file(GLOB GCC_INCLUDE_DIR "${PSPDEV}/lib/gcc/psp/*/include")
  target_compile_options(${PROJECT_NAME} PRIVATE
      -isystem ${GCC_INCLUDE_DIR}
  )

  create_pbp_file(
    TARGET ${PROJECT_NAME}
    TITLE change this in CMakeLists.txt
    ICON_PATH "${CMAKE_CURRENT_SOURCE_DIR}/assets/logo.png"
    BUILD_PRX=1
    ENC_PRX=1
  )
  # Copy assets at build time
  add_custom_command(TARGET ${PROJECT_NAME} POST_BUILD
      COMMAND ${CMAKE_COMMAND} -E copy_directory
          ${CMAKE_CURRENT_SOURCE_DIR}/assets
          $<TARGET_FILE_DIR:${PROJECT_NAME}>/assets
  )
endif()
